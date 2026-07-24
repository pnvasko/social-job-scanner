package telegram

import (
	"socialScanner/internal/models"

	"context"
	"fmt"
	"time"
)

// saveMessages upserts the messages into the messages table, keyed by the
// telegram identity (account, peer kind, peer id, message id). Mutable fields
// (text, edit date, counters, media, deleted flag) are refreshed on conflict;
// the FTS index is kept in sync by triggers. In the same transaction each
// affected peer row gets its sync state (last_message_id, last_message_date,
// last_synced_at) updated. Returns the number of rows saved.
func (cli *Client) saveMessages(ctx context.Context, msgs []*models.TelegramMessage) (int, error) {
	if len(msgs) == 0 {
		return 0, nil
	}

	tx, err := cli.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO messages (account_id, peer_kind, peer_id, message_id,
                      sender_kind, sender_id, date, edit_date, text,
                      reply_to_message_id, topic_id, grouped_id,
                      views, forwards, replies,
                      media_type, media_id, service_action, deleted, raw_json, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id, peer_kind, peer_id, message_id) DO UPDATE SET
    sender_kind    = excluded.sender_kind,
    sender_id      = excluded.sender_id,
    edit_date      = excluded.edit_date,
    text           = excluded.text,
    views          = excluded.views,
    forwards       = excluded.forwards,
    replies        = excluded.replies,
    media_type     = excluded.media_type,
    media_id       = excluded.media_id,
    service_action = excluded.service_action,
    deleted        = excluded.deleted,
    raw_json       = excluded.raw_json,
    status 		   = excluded.status`)
	if err != nil {
		return 0, fmt.Errorf("prepare upsert: %w", err)
	}
	defer stmt.Close()

	saved := 0
	for _, m := range msgs {
		var editDate any
		if m.EditDate != nil {
			editDate = m.EditDate.UTC()
		}
		status := models.Incoming
		if m.Status != "" {
			status = m.Status
		}
		if _, err := stmt.ExecContext(ctx,
			m.AccountID, string(m.PeerKind), m.PeerID, m.MessageID,
			string(m.SenderKind), m.SenderID, m.Date.UTC(), editDate, m.Text,
			m.ReplyToMessageID, m.TopicID, m.GroupedID,
			m.Views, m.Forwards, m.Replies,
			m.MediaType, m.MediaID, m.ServiceAction, m.Deleted, m.RawJSON, status,
		); err != nil {
			return 0, fmt.Errorf("save message %s/%d/%d: %w", m.PeerKind, m.PeerID, m.MessageID, err)
		}
		saved++
	}

	// newest saved message per peer -> peers sync state, in the same tx
	type peerKey struct {
		accountID int64
		kind      models.PeerKind
		peerID    int64
	}
	latest := make(map[peerKey]*models.TelegramMessage)
	for _, m := range msgs {
		k := peerKey{m.AccountID, m.PeerKind, m.PeerID}
		if cur, ok := latest[k]; !ok || m.MessageID > cur.MessageID {
			latest[k] = m
		}
	}

	now := time.Now()
	for k, m := range latest {
		if err := savePeerSyncState(ctx, tx, k.accountID, k.kind, k.peerID, m.MessageID, m.Date, now); err != nil {
			return 0, fmt.Errorf("update sync state of peer %s/%d: %w", k.kind, k.peerID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}

	return saved, nil
}
