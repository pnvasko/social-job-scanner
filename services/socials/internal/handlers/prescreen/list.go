package prescreen

import (
	"encoding/json"
	"fmt"
	"net/http"
	"socialScanner/internal/models"
	"strings"
	"time"

	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type messageRow struct {
	ID           string           `json:"id"`
	Text         string           `json:"text"`
	Date         time.Time        `json:"date"`
	Views        int              `json:"views"`
	Forwards     int              `json:"forwards"`
	Replies      int              `json:"replies"`
	Title        string           `json:"title"`
	Username     string           `json:"username"`
	MessageID    int              `json:"message_id"`
	Link         string           `json:"link"`
	Priority     string           `json:"priority"`
	Reason       string           `json:"reason"`
	Status       string           `json:"status"`
	MatchedStack []string         `json:"matched_stack"`
	DetectedRole string           `json:"detected_role"`
	Result       *models.JobMatch `json:"result"`
}

func (h *Handler) List(w http.ResponseWriter, req bunrouter.Request) error {
	ctx := req.Context()
	span := trace.SpanFromContext(ctx)
	defer span.End()
	h.logger.Ctx(ctx).Sugar().Infof("api.prescreen.List: %s", req.Method)

	const sqlSelect = `
SELECT
	m.id, m.text, m.date,
	m.views, m.forwards, m.replies, m.message_id, m.peer_id,
	p.title, p.username,
	me.priority, me.reason, me.status, me.matched_stack, me.detected_role,
	me.result
FROM messages m
	JOIN peers p ON m.peer_id = p.tg_id
	LEFT OUTER JOIN message_estimates me ON m.id = me.message_id
WHERE me.message_id IS NOT NULL AND me.priority != 'low' AND me.status != 'rejected';`

	rows, err := h.db.QueryContext(ctx, sqlSelect)
	if err != nil {
		return h.logger.HttpError(w, req.Request, http.StatusInternalServerError, "failed get data from store", err)
	}
	defer rows.Close()
	var messages []messageRow
	for rows.Next() {
		var m messageRow
		var matchedStack string
		var peerID int64
		var result []byte
		if err := rows.Scan(
			&m.ID,
			&m.Text,
			&m.Date,
			&m.Views,
			&m.Forwards,
			&m.Replies,
			&m.MessageID,
			&peerID,
			&m.Title,
			&m.Username,
			&m.Priority,
			&m.Reason,
			&m.Status,
			&matchedStack,
			&m.DetectedRole,
			&result,
		); err != nil {
			return fmt.Errorf("scan message: %w", err)
		}
		if len(result) > 0 {
			var jm models.JobMatch
			if err := json.Unmarshal(result, &jm); err != nil {
				h.logger.Ctx(ctx).Error("unmarshal job match", zap.Error(err))
			} else {
				m.Result = &jm
			}
		}
		m.MatchedStack = strings.Split(matchedStack, ",")
		m.Link = telegramLink(m.Username, peerID, m.MessageID)
		messages = append(messages, m)
	}

	return h.logger.HttpOk(w, req.Request, http.StatusOK, messages)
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
