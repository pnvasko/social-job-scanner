package estimator

import (
	"context"
	"database/sql"
	"fmt"
	"socialScanner/internal/common"
	config2 "socialScanner/internal/config"
	"socialScanner/internal/models"
	"socialScanner/socials/internal/analyzer"
	"time"

	"github.com/segmentio/encoding/json"
)

// estimateChannels groups the stored messages of every peer in the given
// status by channel and asks the analyzer to rate each channel as a whole.
func estimateChannels(
	ctx context.Context,
	analyzerCmd chan *analyzer.Command,
	db *sql.DB, status models.Status,
	log *common.Logger,
) error {
	const sqlSelect = `
SELECT p.tg_id, p.title, m.id, m.date, m.text
FROM messages m
	JOIN peers p ON m.peer_id = p.tg_id
WHERE p.status = ?
  AND m.text != ''
  AND m.date >= ?
ORDER BY p.tg_id, m.date DESC;`

	// full history for the window the verdict is normalised against
	cutoff := time.Now().AddDate(0, 0, -config2.InitialBackfillDays).UTC()

	rows, err := db.QueryContext(ctx, sqlSelect, status, cutoff)
	if err != nil {
		return fmt.Errorf("select channel messages: %w", err)
	}
	defer rows.Close()

	byChannel := make(map[int64]*channelMessages)
	var order []int64
	for rows.Next() {
		var (
			tgID      int64
			title     string
			messageID string
			date      time.Time
			text      string
		)
		if err := rows.Scan(&tgID, &title, &messageID, &date, &text); err != nil {
			return fmt.Errorf("scan channel message: %w", err)
		}

		ch, ok := byChannel[tgID]
		if !ok {
			ch = &channelMessages{tgID: tgID, title: title}
			byChannel[tgID] = ch
			order = append(order, tgID)
		}
		ch.messages = append(ch.messages, channelMessage{
			Id:   messageID,
			Date: date.Format(time.RFC3339),
			Text: truncate(text, maxMessageChars),
			at:   date,
		})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate channel messages: %w", err)
	}

	estimated := 0
	for _, tgID := range order {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		ch := byChannel[tgID]

		// Send every message in the window, subject to a size ceiling. When
		// the ceiling truncates the tail, report the span actually covered
		// instead of the nominal window: dividing a partial sample by the full
		// window understates the rate and penalises busy channels.
		sent, windowDays := fitChannelWindow(ch.messages, config2.InitialBackfillDays)

		chi := channelInput{
			// the prompt treats window_days as authoritative
			WindowDays: windowDays,
			Messages:   sent,
		}

		verdictData, err := estimateChannel(ctx, analyzerCmd, chi.messagesToMarkdown())
		if err != nil {
			log.Ctx(ctx).Sugar().Warnf("estimate channel %d %q: %v", ch.tgID, ch.title, err)
			continue
		}
		result := extraction{}
		if err := json.Unmarshal([]byte(verdictData), &result); err != nil {
			return fmt.Errorf("decode channel extraction: %w", err)
		}

		c := Classifier{
			TargetTech: map[string]bool{
				"go": true, "python": true, "vue": true, "rust": true,
			},
			AcceptedWork: map[string]bool{
				"fully_remote": true,
				// remote_optional deliberately OUT: your profile is remote-only.
				// Add "remote_optional": true if hybrid is acceptable.
			},
			AcceptedLevels: map[string]bool{
				"senior": true, "lead": true, "staff": true,
				"principal": true, "engineering_manager": true, "head_of_engineering": true,
				// "middle" OUT -> the AppMagic [junior middle] Go role stays a hard non-match.
			},

			// Primary gate (all three required)
			PrimaryFullPerWeek: 2.0,
			PrimaryMinFulls:    3,
			PrimaryMinSignal:   0.05,

			// Secondary gate (any one)
			SecondaryFullPerWeek:     0.5,
			SecondaryMinFulls:        2,
			SecondaryRelevantPerWeek: 1.0,
		}

		ce, err := postClassifyAndEstimate(
			&c,
			result,
			windowDays, // span actually covered by the sent messages
			len(sent),  // messages the extraction actually saw
		)
		if err != nil {
			log.Ctx(ctx).Sugar().Warnf("estimate channel %d %q: %v", ch.tgID, ch.title, err)
			continue
		}

		estimated++
		log.Ctx(ctx).Sugar().Infof(
			"channel %d %q (%d/%d msgs, %dd): %s full=%d partial=%d full/wk=%.2f normalized=%d invalid=%d",
			ch.tgID, ch.title, len(sent), len(ch.messages), windowDays,
			ce.Recommendation, ce.FullMatches, ce.PartialMatches, ce.FullPerWeek,
			ce.Normalized, len(ce.Invalid),
		)

		ceData, err := json.Marshal(ce)
		if err != nil {
			log.Ctx(ctx).Sugar().Warnf("failed marshal result %d %q: %v", ch.tgID, ch.title, err)
			continue
		}
		sqlUpdate := `
UPDATE peers SET
	estimate = ?,
	status = ?
WHERE tg_id = ?;`
		var st = models.Rejected
		if ce.Recommendation == RecPrimary || ce.Recommendation == RecSecondary {
			st = models.Approved
		}

		_, err = db.ExecContext(ctx, sqlUpdate, ceData, st, ch.tgID)
		if err != nil {
			log.Ctx(ctx).Sugar().Warnf("failed update db record %d %q: %v", ch.tgID, ch.title, err)
			continue
		}
	}

	log.Ctx(ctx).Sugar().Infof("estimated %d of %d channels", estimated, len(order))

	return nil
}
