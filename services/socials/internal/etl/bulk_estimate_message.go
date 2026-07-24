package etl

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"runtime"
	"socialScanner/internal/common"
	"socialScanner/internal/models"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// estimateWindowDays: only messages of the last days are estimated.
const estimateWindowDays = 7

// maxEstimatesPerRun caps one run; cpu inference takes ~15-20s per message,
// the backlog is picked up by the next run.
const maxEstimatesPerRun = 500

// estimateTimeoutSec bounds one analyzer round trip, including queueing
// behind other requests (-np 1).
const estimateTimeoutSec = 120

// BulkEstimateMessages runs the analyzer over recently loaded messages that
// have no estimate yet and stores the verdicts in message_estimates. Failing
// messages are logged and skipped; they are retried on the next run.
func BulkEstimateMessages(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	cmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	const sqlSelect = `
SELECT
	m.id, m.text, m.peer_id,
	m.normalized_text, m.text_hash_lo, m.text_hash_hi,
	m.simhash, m.embedding, m.duplicate, m.duplicate_of, m.duplicate_type
FROM messages m
	LEFT OUTER JOIN message_estimates me ON m.id = me.message_id
WHERE me.message_id ISNULL
  AND m.text != ''
  AND m.date >= ?
ORDER BY m.date DESC;`

	since := time.Now().AddDate(0, 0, -estimateWindowDays).UTC()
	fmt.Printf("todo.since: %s\n", since)
	rows, err := db.QueryContext(ctx, sqlSelect, since)
	if err != nil {
		return fmt.Errorf("select messages: %w", err)
	}
	defer rows.Close()

	var messages []*messageRow
	for rows.Next() {
		var m messageRow
		// These columns are nullable and only populated once a message has been
		// normalized/deduplicated; a freshly loaded message has them NULL, so
		// scan through Null* wrappers and treat NULL as the zero value.
		var (
			lo, hi      sql.NullInt64
			simHash     sql.NullInt64
			duplicateOf sql.NullString
		)
		if err := rows.Scan(
			&m.id,
			&m.text,
			&m.peerId,
			&m.normalizedText,
			&lo, &hi,
			&simHash,
			&m.embedding,
			&m.duplicate,
			&duplicateOf,
			&m.duplicateType,
		); err != nil {
			return fmt.Errorf("scan message: %w", err)
		}
		m.textHash = joinToUint64(lo.Int64, hi.Int64)
		m.simHash = uint64(simHash.Int64)
		m.duplicateOf = duplicateOf.String
		messages = append(messages, &m)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate messages: %w", err)
	}
	logger.Ctx(ctx).Sugar().Infof("load messages complete, total [%d]", len(messages))

	if len(messages) == 0 {
		logger.Ctx(ctx).Info("no messages to processing")
		return nil
	}

	// deduplication start
	peerIdsMap := map[int][]*messageRow{}
	for _, m := range messages {
		peerIdsMap[m.peerId] = append(peerIdsMap[m.peerId], m)
	}

	// Build one placeholder per distinct peer_id; database/sql does not expand a
	// slice bound to a single "?", so IN (?) would match nothing.
	placeholders := make([]string, 0, len(peerIdsMap))
	peerArgs := make([]any, 0, len(peerIdsMap))
	for peerId := range peerIdsMap {
		placeholders = append(placeholders, "?")
		peerArgs = append(peerArgs, peerId)
	}

	sqlHashSelect := fmt.Sprintf(`
SELECT
	m.id, m.peer_id, m.text_hash_lo, m.text_hash_hi
FROM messages m
WHERE m.text_hash_lo != 0 AND m.text_hash_hi != 0
  AND m.peer_id IN (%s)
ORDER BY m.date DESC;`, strings.Join(placeholders, ","))

	hashRows, err := db.QueryContext(ctx, sqlHashSelect, peerArgs...)
	if err != nil {
		return fmt.Errorf("select message hashes: %w", err)
	}
	defer hashRows.Close()

	// idsByHash maps a text hash to every message id carrying it, across the
	// channels in this batch — the lookup the dedup pass consults.
	idsByHash := map[uint64][]string{}
	for hashRows.Next() {
		var (
			id     string
			peerId int
			lo, hi int64
		)
		if err := hashRows.Scan(&id, &peerId, &lo, &hi); err != nil {
			return fmt.Errorf("scan message hash: %w", err)
		}
		h := joinToUint64(lo, hi)
		idsByHash[h] = append(idsByHash[h], id)
	}
	if err := hashRows.Err(); err != nil {
		return fmt.Errorf("iterate message hashes: %w", err)
	}
	logger.Ctx(ctx).Sugar().Infof("load message hashes complete, peers [%d], hash [%d]", len(peerIdsMap), len(idsByHash))

	matchCfg := DefaultMatchConfig()
	matchMap := map[Class][]*messageRow{}
	for _, m := range messages {
		// Normalization
		normalized, normUpdated := normalizeMessage(m.text)
		m.normalizedText = normalized
		// hash
		hash, hashUpdated := buildMessageHash(m.textHash, m.normalizedText)
		m.textHash = hash
		m.updated = normUpdated || hashUpdated

		// duplicate iff another message already carries this hash
		canonical := ""
		for _, id := range idsByHash[m.textHash] {
			if id != m.id {
				canonical = id
				break
			}
		}
		if canonical != "" {
			m.duplicate = 1
			m.duplicateOf = canonical
			m.duplicateType = "exact" // schema enum: '', 'exact', 'near', 'semantic'
			m.result = &Result{Class: ClassDuplicate, Reason: "duplicate of " + canonical}
			matchMap[ClassDuplicate] = append(matchMap[ClassDuplicate], m)
			continue
		}
		idsByHash[m.textHash] = append(idsByHash[m.textHash], m.id)

		// prefilter
		v := Match(m.normalizedText, matchCfg)
		if _, ok := matchMap[v.Class]; !ok {
			matchMap[v.Class] = []*messageRow{}
		}
		m.result = &v
		matchMap[v.Class] = append(matchMap[v.Class], m)
	}
	// deduplication finish

	// Persist dedup state (messages) and prefilter verdicts (message_estimates)
	// in a single transaction.
	msgUpdated, estSaved, err := persistResults(ctx, db, messages)
	if err != nil {
		return fmt.Errorf("persist results: %w", err)
	}
	logger.Ctx(ctx).Sugar().Infof("dedup and prefilter persisted, new candidates: [%d], updated messages: [%d]", estSaved, msgUpdated)

	failed := 0
	targets := matchMap[ClassTarget]
	bar := newProgress("estimating", len(targets))
	for i, m := range targets {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		v, err := estimateOne(ctx, cmd, m.text)
		if err != nil {
			failed++
			logger.Ctx(ctx).Warn("estimate message failed", zap.String("messageId", m.id), zap.Error(err))
			v = &verdict{Reason: "failed", Priority: "low"}
		}
		if err := saveEstimate(ctx, m.id, models.Incoming, v, db); err != nil {
			failed++
			logger.Ctx(ctx).Warn("save estimate failed", zap.String("messageId", m.id), zap.Error(err))
		}

		bar.update(i + 1)
	}
	estimated := bar.totalProgressed()
	bar.finish()

	runtime.GC()

	logger.Ctx(ctx).Sugar().Infof("estimate done, estimating [%d], finish [%d], error [%d]", len(messages), estimated, failed)
	return nil
}

// estimateOne runs one EstimateMessage round trip through the analyzer and
// parses the verdict.
func estimateOne(ctx context.Context, cmd chan *analyzer.Command, text string) (*verdict, error) {
	c := analyzer.NewCommand(ctx, analyzer.EstimateMessage, &analyzer.Request{Data: text}, estimateTimeoutSec)
	defer c.Close()

	select {
	case cmd <- c:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	var resp *analyzer.Response
	select {
	case resp = <-c.Response:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if resp == nil {
		return nil, fmt.Errorf("empty response")
	}
	if resp.Error != nil {
		return nil, resp.Error
	}
	answer, ok := resp.Data.(string)
	if !ok {
		return nil, fmt.Errorf("unexpected response data type %T", resp.Data)
	}

	var v verdict
	if err := json.Unmarshal([]byte(answer), &v); err != nil {
		return nil, fmt.Errorf("decode verdict %q: %w", answer, err)
	}

	switch v.Priority {
	case "low", "middle", "high":
	default:
		return nil, fmt.Errorf("invalid priority %q in verdict %q", v.Priority, answer)
	}

	// The grammar bounds matched_stack length but cannot enforce uniqueness, so
	// the model may repeat a tech; collapse duplicates before storing.
	v.MatchedStack = uniqueStrings(v.MatchedStack)

	return &v, nil
}

// uniqueStrings returns xs with duplicates removed, order preserved.
func uniqueStrings(xs []string) []string {
	if len(xs) < 2 {
		return xs
	}
	seen := make(map[string]struct{}, len(xs))
	out := xs[:0]
	for _, x := range xs {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return out
}

// saveEstimate upserts the verdict for the message.
func saveEstimate(ctx context.Context, messageID string, status models.Status, v *verdict, db *sql.DB) error {
	stack, err := json.Marshal(v.MatchedStack)
	if err != nil {
		return fmt.Errorf("marshal matched stack: %w", err)
	}

	_, err = db.ExecContext(ctx, `
INSERT INTO message_estimates (message_id, priority, reason, matched_stack, detected_role, detected_level, is_spam, status, estimated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT (message_id) DO UPDATE SET
    priority       = excluded.priority,
    reason         = excluded.reason,
    matched_stack  = excluded.matched_stack,
    detected_role  = excluded.detected_role,
    detected_level = excluded.detected_level,
    is_spam        = excluded.is_spam,
    status        = excluded.status,
    estimated_at   = excluded.estimated_at;`,
		messageID, v.Priority, v.Reason, string(stack), v.DetectedRole, v.DetectedLevel, v.IsSpam, status,
	)
	return err
}

func splitUint64(v uint64) (lo, hi int64) {
	return int64(v & 0xFFFFFFFF), int64(v >> 32)
}

func joinToUint64(lo, hi int64) uint64 {
	return uint64(uint32(lo)) | uint64(uint32(hi))<<32
}

// persistResults writes the run's output in a single transaction: the dedup
// state (normalization, text hash, duplicate flags) back to messages, and the
// prefilter verdict into message_estimates for every message not routed to the
// LLM (every class except ClassTarget). Either both land or neither does.
//
// A prefilter-only estimate sets no LLM fields — priority stays empty and reason
// carries the class — so it is distinguishable from an LLM verdict; result holds
// the full serialized Result. Storing the estimate row also stops the message
// matching the "no estimate yet" select on the next run.
func persistResults(ctx context.Context, db *sql.DB, messages []*messageRow) (msgUpdated, estSaved int, err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	updateMsg, err := tx.PrepareContext(ctx, `
UPDATE messages SET
	normalized_text = ?,
	text_hash_lo    = ?,
	text_hash_hi    = ?,
	duplicate       = ?,
	duplicate_of    = ?,
	duplicate_type  = ?,
	updated_at      = CURRENT_TIMESTAMP
WHERE id = ?;`)
	if err != nil {
		return 0, 0, fmt.Errorf("prepare update messages: %w", err)
	}
	defer updateMsg.Close()

	insertEst, err := tx.PrepareContext(ctx, `
INSERT INTO message_estimates (message_id, priority, reason, matched_stack, detected_role, detected_level, is_spam, status, result, estimated_at)
VALUES (?, '', ?, '[]', '', '', ?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT (message_id) DO UPDATE SET
	reason       = excluded.reason,
	is_spam      = excluded.is_spam,
	status       = excluded.status,
	result       = excluded.result,
	estimated_at = excluded.estimated_at;`)
	if err != nil {
		return 0, 0, fmt.Errorf("prepare insert estimates: %w", err)
	}
	defer insertEst.Close()

	for _, m := range messages {
		// messages: only rows whose computed state changed.
		if m.updated || m.duplicate == 1 {
			lo, hi := splitUint64(m.textHash)
			// duplicate_of is NOT NULL in this schema: "" means "no duplicate".
			if _, err := updateMsg.ExecContext(ctx,
				m.normalizedText, lo, hi,
				m.duplicate, m.duplicateOf, m.duplicateType,
				m.id,
			); err != nil {
				return msgUpdated, estSaved, fmt.Errorf("update message %s: %w", m.id, err)
			}
			msgUpdated++
		}

		// message_estimates: prefilter verdict for everything except ClassTarget.
		if m.result == nil || m.result.Class == ClassTarget {
			continue
		}

		reason := fmt.Sprintf("%s: %s", m.result.Class, m.result.Reason)
		isSpam := 0
		if m.result.Class == ClassNoise {
			isSpam = 1
		}
		result, err := json.Marshal(m.result)
		if err != nil {
			return msgUpdated, estSaved, fmt.Errorf("marshal result %s: %w", m.id, err)
		}
		if _, err := insertEst.ExecContext(ctx, m.id, reason, isSpam, string(models.Rejected), result); err != nil {
			return msgUpdated, estSaved, fmt.Errorf("insert estimate %s: %w", m.id, err)
		}
		estSaved++
	}

	if err := tx.Commit(); err != nil {
		return msgUpdated, estSaved, fmt.Errorf("commit: %w", err)
	}
	return msgUpdated, estSaved, nil
}

// normalizeMessage returns the hash-normalized form of the raw text and whether
// it differs from the input (i.e. whether the stored value should be rewritten).
func normalizeMessage(s string) (string, bool) {
	normalized := common.HybridNormalize(s)
	return normalized, normalized != s
}

func buildMessageHash(h uint64, s string) (uint64, bool) {
	if h != 0 {
		return h, false
	}

	if s == "" {
		return 0, false
	}

	return common.BuildMessageHash(s, false), true
}

func BuildSemanticHash(s string, orderInsensitive bool) uint64 {
	return 0
}
