package telegram

import (
	"socialScanner/internal/models"

	"context"
	"database/sql"
	"time"
)

// dbExecutor abstracts *sql.DB and *sql.Tx so peer statements can run either
// on the pool or inside an enclosing transaction.
type dbExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// savePeerSyncState upserts only the sync columns of a peer row: the newest
// seen message and the retrieval time. Metadata columns are never touched; a
// missing row is created bare so the state is not lost for unknown peers.
// last_message_id only moves forward.
func savePeerSyncState(ctx context.Context, ex dbExecutor, accountID int64, kind models.PeerKind, tgID int64,
	lastMessageID int, lastMessageDate time.Time, syncedAt time.Time) error {
	var msgDate any
	if !lastMessageDate.IsZero() {
		msgDate = lastMessageDate.UTC()
	}

	_, err := ex.ExecContext(ctx, `
INSERT INTO peers (account_id, kind, tg_id, last_message_id, last_message_date, last_synced_at, enabled)
VALUES (?, ?, ?, ?, ?, ?, 1)
ON CONFLICT (account_id, kind, tg_id) DO UPDATE SET
    last_message_id   = CASE WHEN excluded.last_message_id > peers.last_message_id THEN excluded.last_message_id ELSE peers.last_message_id END,
    last_message_date = CASE WHEN excluded.last_message_id > peers.last_message_id THEN excluded.last_message_date ELSE peers.last_message_date END,
    last_synced_at    = excluded.last_synced_at`,
		accountID, string(kind), tgID, lastMessageID, msgDate, syncedAt.UTC(),
	)

	return err
}

// savePeer upserts peer metadata without touching the sync state columns
// (last_message_id, last_message_date, last_synced_at). A manually disabled
// peer stays disabled: enabled is only set on insert.
func (cli *Client) savePeer(ctx context.Context, p *models.TelegramPeer) error {
	_, err := cli.db.ExecContext(ctx, `
INSERT INTO peers (account_id, kind, tg_id, access_hash, title, username,
                   broadcast, megagroup, forum, verified, forbidden, enabled)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (account_id, kind, tg_id) DO UPDATE SET
    access_hash = excluded.access_hash,
    title       = excluded.title,
    username    = excluded.username,
    broadcast   = excluded.broadcast,
    megagroup   = excluded.megagroup,
    forum       = excluded.forum,
    verified    = excluded.verified,
    forbidden   = excluded.forbidden`,
		p.AccountID, string(p.Kind), p.ID, p.AccessHash, p.Title, p.Username,
		p.Broadcast, p.Megagroup, p.Forum, p.Verified, p.Forbidden, p.Enabled,
	)

	return err
}

// savePeerSynced upserts the peer metadata and records when its messages were
// last retrieved, together with the newest message seen. When the fetch
// returned no messages (LastMessageID == 0) the previously stored message
// columns are kept.
func (cli *Client) savePeerSynced(ctx context.Context, p *models.TelegramPeer) error {
	if err := cli.savePeer(ctx, p); err != nil {
		return err
	}

	return savePeerSyncState(ctx, cli.db, p.AccountID, p.Kind, p.ID,
		p.LastMessageID, p.LastMessageDate, p.LastSyncedAt)
}
