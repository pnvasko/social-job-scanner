package etl

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"socialScanner/internal/common"
	"socialScanner/internal/models"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"

	"github.com/segmentio/encoding/json"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

func BulkFinallyMessages(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	cmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	const sqlSelect = `
SELECT
	m.id, m.normalized_text
FROM messages m
	LEFT OUTER JOIN message_estimates me ON m.id = me.message_id
WHERE me.message_id IS NOT NULL
  	AND me.priority = 'high'
	AND me.status = 'incoming'
ORDER BY m.date DESC;`
	rows, err := db.QueryContext(ctx, sqlSelect)
	if err != nil {
		return fmt.Errorf("select messages: %w", err)
	}
	defer rows.Close()

	var finally []*messageRow
	for rows.Next() {
		var m messageRow
		if err := rows.Scan(
			&m.id,
			&m.normalizedText,
		); err != nil {
			return fmt.Errorf("scan message: %w", err)
		}
		finally = append(finally, &m)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate messages: %w", err)
	}

	logger.Ctx(ctx).Info("load finally messages complete", zap.Int("total", len(finally)))
	bar := newProgress("finally estimating", len(finally))
	failed := 0
	for i, m := range finally {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		answer, err := estimateJob(ctx, cmd, m.normalizedText)
		if err != nil {
			failed++
			logger.Ctx(ctx).Warn("estimate job failed", zap.String("messageId", m.id), zap.Error(err))
			bar.update(i + 1)
			continue
		}
		if err := saveJobMatch(ctx, db, m.id, answer); err != nil {
			failed++
			logger.Ctx(ctx).Warn("save job match failed", zap.String("messageId", m.id), zap.Error(err))
		}
		bar.update(i + 1)
	}

	bar.finish()
	runtime.GC()

	logger.Ctx(ctx).Info("bulk finally estimate done", zap.Int("messages", len(finally)), zap.Int("failed", failed))
	return nil
}

// estimateJob runs one EstimateJob round trip through the analyzer (OpenAI, rich
// job/candidate match schema) and returns the raw JSON output.
func estimateJob(ctx context.Context, cmd chan *analyzer.Command, text string) (string, error) {
	c := analyzer.NewCommand(ctx, analyzer.EstimateJobMatch, &analyzer.Request{Data: text}, estimateTimeoutSec)
	defer c.Close()

	select {
	case cmd <- c:
	case <-ctx.Done():
		return "", ctx.Err()
	}

	var resp *analyzer.Response
	select {
	case resp = <-c.Response:
	case <-ctx.Done():
		return "", ctx.Err()
	}

	if resp == nil {
		return "", fmt.Errorf("empty response")
	}
	if resp.Error != nil {
		return "", resp.Error
	}
	answer, ok := resp.Data.(string)
	if !ok {
		return "", fmt.Errorf("unexpected response data type %T", resp.Data)
	}
	return answer, nil
}

// saveJobMatch stores the EstimateJob result on the existing estimate row: the
// full JSON in result, and status derived from the application recommendation.
func saveJobMatch(ctx context.Context, db *sql.DB, messageID, answer string) error {
	var jm models.JobMatch
	if err := json.Unmarshal([]byte(answer), &jm); err != nil {
		return fmt.Errorf("decode job match %q: %w", answer, err)
	}

	status := models.Closed
	if jm.ApplicationRecommended {
		status = models.Recommended
	}

	_, err := db.ExecContext(ctx, `
UPDATE message_estimates SET
	status       = ?,
	result       = ?,
	estimated_at = CURRENT_TIMESTAMP
WHERE message_id = ?;`,
		string(status), []byte(answer), messageID,
	)
	return err
}
