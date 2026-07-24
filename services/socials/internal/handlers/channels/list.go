package channels

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type channelRow struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	Status       string           `json:"status"`
	LastSyncedAt time.Time        `json:"last_synced_at"`
	Estimate     *channelEstimate `json:"estimate"`
	Total        int              `json:"total"`
	Incoming     int              `json:"incoming"`
	Pending      int              `json:"pending"`
	Closed       int              `json:"closed"`
	Rejected     int              `json:"rejected"`
}
type channelEstimate struct {
	Recommendation       string  `json:"recommendation"`
	WindowDays           int     `json:"window_days"`
	TotalMessages        int     `json:"total_messages"`
	UniqueVacancies      int     `json:"unique_vacancies"`
	FullMatches          int     `json:"full_matches"`
	PartialMatches       int     `json:"partial_matches"`
	InsufficientEvidence int     `json:"insufficient_evidence"`
	NonMatches           int     `json:"non_matches"`
	CandidatePosts       int     `json:"candidate_posts"`
	SignalRate           float64 `json:"signal_rate"`
	FullPerWeek          float64 `json:"full_per_week"`
	RelevantPerWeek      float64 `json:"relevant_per_week"`
	FullFitRate          float64 `json:"full_fit_rate"`
	Normalized           int     `json:"normalized"`
}

func (h *Handler) List(w http.ResponseWriter, req bunrouter.Request) error {
	ctx := req.Context()
	span := trace.SpanFromContext(ctx)
	defer span.End()
	h.logger.Ctx(ctx).Sugar().Infof("api.channels.List: %s", req.Method)

	const sqlSelect = `
WITH stat as (
    SELECT
        p.id AS peer_id,
        COUNT(*) AS total,
        SUM(CASE WHEN me.status = 'incoming' THEN 1 ELSE 0 END) AS incoming,
        SUM(CASE WHEN me.status = 'pending'  THEN 1 ELSE 0 END) AS pending,
        SUM(CASE WHEN me.status = 'closed'   THEN 1 ELSE 0 END) AS closed,
        SUM(CASE WHEN me.status = 'rejected' THEN 1 ELSE 0 END) AS rejected
    FROM peers p
        LEFT JOIN messages m ON p.tg_id = m.peer_id
        LEFT JOIN message_estimates me ON m.id = me.message_id
    GROUP BY p.id)
SELECT
    p.id, p.title, p.status, p.last_synced_at, p.estimate,
    s.total, s.incoming, s.pending, s.closed, s.rejected
FROM peers p 
    JOIN stat s ON p.id = s.peer_id
ORDER BY s.total DESC`

	rows, err := h.db.QueryContext(ctx, sqlSelect)
	if err != nil {
		return h.logger.HttpError(w, req.Request, http.StatusInternalServerError, "failed get data from store", err)
	}
	defer rows.Close()
	var channels []*channelRow
	for rows.Next() {
		var ch channelRow
		var lastSyncedAt sql.NullTime
		var estimate []byte
		if err := rows.Scan(
			&ch.ID,
			&ch.Title,
			&ch.Status,
			&lastSyncedAt,
			&estimate,
			&ch.Total,
			&ch.Incoming,
			&ch.Pending,
			&ch.Closed,
			&ch.Rejected,
		); err != nil {
			return fmt.Errorf("scan message: %w", err)
		}

		if lastSyncedAt.Valid {
			ch.LastSyncedAt = lastSyncedAt.Time
		}

		if len(estimate) > 0 {
			if err := json.Unmarshal(estimate, &ch.Estimate); err != nil {
				h.logger.Ctx(ctx).Info("failed get channel estimate", zap.Error(err))
			}
		}

		channels = append(channels, &ch)
	}

	return h.logger.HttpOk(w, req.Request, http.StatusOK, channels)
}

// telegramLink builds a native tg:// deep link to the source message, which
// opens the Telegram app directly instead of the t.me website. Public peers
// (with a username) use tg://resolve; private channels/supergroups use
// tg://privatepost, which only opens for members.
func telegramLink(username string, peerID int64, messageID int) string {
	if messageID == 0 {
		return ""
	}
	if username != "" {
		return fmt.Sprintf("tg://resolve?domain=%s&post=%d", username, messageID)
	}
	if peerID != 0 {
		return fmt.Sprintf("tg://privatepost?channel=%d&post=%d", peerID, messageID)
	}
	return ""
}
