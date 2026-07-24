package telegram

import (
	"socialScanner/internal/models"

	"context"
	"fmt"
	"time"

	"github.com/gotd/td/telegram/query/messages"
)

// getPeerMessages collects the messages of the last `day` days from a single
// peer: supergroup, channel, group or user. History is fetched newest first,
// so pagination stops at the first message older than the cutoff date. On
// success the peer's sync state (last retrieval time, newest message) is
// persisted to the peers table.
func (cli *Client) getPeerMessages(ctx context.Context, c any, day int) ([]*models.TelegramMessage, error) {
	peer, input, err := peerFromEntity(c)
	if err != nil {
		return nil, err
	}

	if cli.admin != nil {
		peer.AccountID = cli.admin.UserID
	}
	since := time.Now().AddDate(0, 0, -day)

	iter := messages.NewQueryBuilder(cli.client.API()).
		GetHistory(input).
		BatchSize(100).
		Iter()

	var result []*models.TelegramMessage
	for iter.Next(ctx) {
		msg := cli.convertMessage(peer.AccountID, peer.Kind, peer.ID, iter.Value().Msg)
		if msg == nil {
			continue
		}
		if msg.Date.Before(since) {
			break
		}
		result = append(result, msg)
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("get history of %s %d: %w", peer.Kind, peer.ID, err)
	}

	// history is newest first, so the first collected message is the latest
	peer.LastSyncedAt = time.Now()
	if len(result) > 0 {
		peer.LastMessageID = result[0].MessageID
		peer.LastMessageDate = result[0].Date
	}
	if err := cli.savePeerSynced(ctx, peer); err != nil {
		cli.logger.Ctx(ctx).Sugar().Warnf("save sync state of %s %d: %v", peer.Kind, peer.ID, err)
	}

	return result, nil
}
