package telegram

import (
	"context"
	"fmt"
	"strings"

	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
)

type DialogInfo struct {
	Kind       string
	ID         int64
	Title      string
	AccessHash int64
	Archived   bool
	Elm        *dialogs.Elem
}

func (cli *Client) collectDialogs(
	ctx context.Context,
	folderID *int,
) ([]DialogInfo, error) {
	query := dialogs.NewQueryBuilder(cli.client.API()).
		GetDialogs().
		BatchSize(100)

	if folderID != nil {
		query.FolderID(*folderID)
	}

	iter := query.Iter()

	result := make([]DialogInfo, 0)

	for iter.Next(ctx) {
		elem := iter.Value()

		switch peer := elem.Peer.(type) {
		case *tg.InputPeerUser:
			user, ok := elem.Entities.User(peer.UserID)
			if !ok {
				continue
			}

			title := strings.TrimSpace(user.FirstName + " " + user.LastName)
			if title == "" {
				title = fmt.Sprintf("user:%d", user.ID)
			}

			result = append(result, DialogInfo{
				Kind:       "private",
				ID:         user.ID,
				Title:      title,
				AccessHash: user.AccessHash,
				Archived:   folderID != nil && *folderID == 1,
				Elm:        &elem,
			})

		case *tg.InputPeerChat:
			chat, ok := elem.Entities.Chat(peer.ChatID)
			if !ok {
				continue
			}

			result = append(result, DialogInfo{
				Kind:     "group",
				ID:       chat.ID,
				Title:    chat.Title,
				Archived: folderID != nil && *folderID == 1,
				Elm:      &elem,
			})

		case *tg.InputPeerChannel:
			channel, ok := elem.Entities.Channel(peer.ChannelID)
			if !ok {
				continue
			}

			kind := "channel"

			switch {
			case channel.Megagroup:
				kind = "supergroup"
			case channel.Broadcast:
				kind = "channel"
			}

			result = append(result, DialogInfo{
				Kind:       kind,
				ID:         channel.ID,
				Title:      channel.Title,
				AccessHash: channel.AccessHash,
				Archived:   folderID != nil && *folderID == 1,
				Elm:        &elem,
			})

		case *tg.InputPeerEmpty:
			// Possible community dialog, forbidden entity,
			// deleted entity, or another unresolved peer.
			cli.logger.Ctx(ctx).Sugar().Debugf(
				"unresolved dialog: type=%T name=%s value=%s",
				elem.Dialog, elem.Dialog.TypeName(), elem.Dialog.String(),
			)

		default:
			cli.logger.Ctx(ctx).Sugar().Debugf(
				"unknown peer: type=%T dialog=%T", elem.Peer, elem.Dialog,
			)
		}
	}

	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("iterate Telegram dialogs: %w", err)
	}

	return result, nil
}
