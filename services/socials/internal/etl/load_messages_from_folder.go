package etl

import (
	"context"
	"database/sql"
	"fmt"
	config2 "socialScanner/internal/config"
	"socialScanner/internal/models"
	"strconv"
	"time"

	"socialScanner/internal/common"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/telegram"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// botId is the peers.id of the command bot dialog; it never holds job posts.
const botId = "c3f05078-1826-42ae-bba4-077cc468d6d2"

// perPeerTimeoutSec bounds one fetch+save round trip to the telegram client.
const perPeerTimeoutSec = 120

// LoadMessagesFromFolder loads new messages for every enabled peer, from
// last_synced_at (rounded up to whole days) until now, using the telegram
// client's SaveChatMessages command. Saving is an upsert, so the day overlap
// is harmless. Failing peers are logged and skipped.
func LoadMessagesFromFolder(
	ctx context.Context,
	status models.Status,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	cmd chan *telegram.ActionCommand,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	logger.Ctx(ctx).Info("Loading messages from folder ETL")
	const sqlSelect = `
SELECT
	id,
	tg_id,
	username,
	title,
	last_message_id,
	last_synced_at
FROM peers
WHERE enabled = 1 
  AND status = ?
  AND id != ?;`

	type peerRow struct {
		id            string
		tgID          int64
		username      string
		title         string
		lastMessageID int
		lastSyncedAt  sql.NullTime
	}

	rows, err := db.QueryContext(ctx, sqlSelect, string(status), botId)
	if err != nil {
		return fmt.Errorf("select peers: %w", err)
	}
	defer rows.Close()

	var peers []peerRow
	for rows.Next() {
		var p peerRow
		if err := rows.Scan(&p.id, &p.tgID, &p.username, &p.title, &p.lastMessageID, &p.lastSyncedAt); err != nil {
			return fmt.Errorf("scan peer: %w", err)
		}
		peers = append(peers, p)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate peers: %w", err)
	}

	failed := 0
	for _, p := range peers {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		days := config2.InitialBackfillDays
		if p.lastSyncedAt.Valid {
			days = int(time.Since(p.lastSyncedAt.Time).Hours()/24) + 1
		}

		// the client resolves a chat by username or, for chats present in
		// the account's dialogs, by numeric id
		ref := p.username
		if ref == "" {
			ref = strconv.FormatInt(p.tgID, 10)
		}

		if err := loadPeer(ctx, cmd, ref, days, status); err != nil {
			failed++
			logger.Ctx(ctx).Warn("load peer messages failed",
				zap.String("peer", p.title), zap.String("ref", ref), zap.Error(err))
			continue
		}

		logger.Ctx(ctx).Debug("peer messages loaded",
			zap.String("peer", p.title), zap.Int("days", days))
	}

	logger.Ctx(ctx).Info("load messages done",
		zap.Int("peers", len(peers)), zap.Int("failed", failed))

	if failed > 0 {
		return fmt.Errorf("failed to load %d of %d peers", failed, len(peers))
	}

	return nil
}

// loadPeer runs one SaveChatMessages round trip through the telegram client.
func loadPeer(ctx context.Context, cmd chan *telegram.ActionCommand, ref string, days int, status models.Status) error {
	c := telegram.NewActionCommand(ctx, telegram.SaveChatMessages, &telegram.CommandRequest{
		Values: &telegram.ChatMessagesRequest{Chat: ref, Days: days, Status: new(status)},
	}, perPeerTimeoutSec)
	defer c.Close()

	select {
	case cmd <- c:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case resp := <-c.Response:
		if resp == nil {
			return fmt.Errorf("empty response")
		}
		return resp.Error
	case <-ctx.Done():
		return ctx.Err()
	}
}
