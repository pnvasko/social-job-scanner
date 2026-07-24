package telegram

import (
	"socialScanner/internal/models"

	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestApplyMigrationsAndSavePeerSynced(t *testing.T) {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := models.ApplyMigrations(ctx, db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	// applying again must be a no-op
	if err := models.ApplyMigrations(ctx, db); err != nil {
		t.Fatalf("re-apply migrations: %v", err)
	}

	cli := &Client{db: db}
	peer := &models.TelegramPeer{
		AccountID:       1,
		Kind:            models.PeerChannel,
		ID:              42,
		AccessHash:      7,
		Title:           "Golang Jobs",
		Username:        "golang_jobs",
		Broadcast:       true,
		Enabled:         true,
		LastMessageID:   100,
		LastMessageDate: time.Now(),
		LastSyncedAt:    time.Now(),
	}
	if err := cli.savePeerSynced(ctx, peer); err != nil {
		t.Fatalf("insert peer: %v", err)
	}

	// second save with a newer message must update, not duplicate
	peer.LastMessageID = 101
	peer.LastSyncedAt = time.Now()
	if err := cli.savePeerSynced(ctx, peer); err != nil {
		t.Fatalf("update peer: %v", err)
	}

	var count, lastID int
	var lastSynced time.Time
	if err := db.QueryRowContext(ctx,
		`SELECT count(*), max(last_message_id) FROM peers WHERE account_id = 1 AND kind = 'channel' AND tg_id = 42`,
	).Scan(&count, &lastID); err != nil {
		t.Fatalf("query peer: %v", err)
	}
	if count != 1 || lastID != 101 {
		t.Fatalf("want 1 row with last_message_id 101, got %d rows, last_message_id %d", count, lastID)
	}

	if err := db.QueryRowContext(ctx,
		`SELECT last_synced_at FROM peers WHERE account_id = 1 AND kind = 'channel' AND tg_id = 42`,
	).Scan(&lastSynced); err != nil {
		t.Fatalf("query last_synced_at: %v", err)
	}
	if lastSynced.IsZero() {
		t.Fatal("last_synced_at not stored")
	}

	// a save without messages must keep the stored message columns
	peer.LastMessageID = 0
	peer.LastMessageDate = time.Time{}
	if err := cli.savePeerSynced(ctx, peer); err != nil {
		t.Fatalf("save without messages: %v", err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT last_message_id FROM peers WHERE account_id = 1 AND kind = 'channel' AND tg_id = 42`,
	).Scan(&lastID); err != nil {
		t.Fatalf("query after empty save: %v", err)
	}
	if lastID != 101 {
		t.Fatalf("empty save must keep last_message_id 101, got %d", lastID)
	}
}

func TestSaveMessages(t *testing.T) {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := models.ApplyMigrations(ctx, db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	cli := &Client{db: db}
	msgs := []*models.TelegramMessage{
		{
			AccountID: 1, PeerKind: models.PeerChannel, PeerID: 42, MessageID: 10,
			SenderKind: models.PeerChannel, SenderID: 42,
			Date: time.Now(), Text: "golang developer wanted",
		},
		{
			AccountID: 1, PeerKind: models.PeerChannel, PeerID: 42, MessageID: 11,
			SenderKind: models.PeerUser, SenderID: 7,
			Date: time.Now(), Text: "rust position",
		},
	}

	saved, err := cli.saveMessages(ctx, msgs)
	if err != nil {
		t.Fatalf("save messages: %v", err)
	}
	if saved != 2 {
		t.Fatalf("want 2 saved, got %d", saved)
	}

	// saving again with edited text must update in place, not duplicate
	msgs[0].Text = "golang developer wanted (remote)"
	if _, err := cli.saveMessages(ctx, msgs); err != nil {
		t.Fatalf("re-save messages: %v", err)
	}

	var count int
	var text string
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM messages`).Scan(&count); err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if count != 2 {
		t.Fatalf("want 2 rows after upsert, got %d", count)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT text FROM messages WHERE account_id = 1 AND peer_kind = 'channel' AND peer_id = 42 AND message_id = 10`,
	).Scan(&text); err != nil {
		t.Fatalf("query message: %v", err)
	}
	if text != "golang developer wanted (remote)" {
		t.Fatalf("text not updated, got %q", text)
	}

	// FTS index must follow the upsert
	var hits int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM messages_fts WHERE messages_fts MATCH 'remote'`,
	).Scan(&hits); err != nil {
		t.Fatalf("fts query: %v", err)
	}
	if hits != 1 {
		t.Fatalf("want 1 fts hit for 'remote', got %d", hits)
	}

	// saving messages must record the peer's sync state in the same tx
	var lastMsgID int
	var lastSynced time.Time
	if err := db.QueryRowContext(ctx,
		`SELECT last_message_id, last_synced_at FROM peers WHERE account_id = 1 AND kind = 'channel' AND tg_id = 42`,
	).Scan(&lastMsgID, &lastSynced); err != nil {
		t.Fatalf("query peer sync state: %v", err)
	}
	if lastMsgID != 11 {
		t.Fatalf("want peers.last_message_id 11, got %d", lastMsgID)
	}
	if lastSynced.IsZero() {
		t.Fatal("peers.last_synced_at not stored")
	}
}
