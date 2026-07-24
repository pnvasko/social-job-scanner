package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gotd/td/tg"
)

// resolvePeer turns a chat reference — numeric peer id or @username — into a
// full entity (*tg.User, *tg.Chat or *tg.Channel) usable with getPeerMessages.
// Numeric ids are looked up in the account's own dialogs, since Telegram only
// hands out the required access hash together with the entity.
func (cli *Client) resolvePeer(ctx context.Context, ref string) (any, error) {
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil {
		ds, err := cli.collectDialogs(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("collect dialogs: %w", err)
		}
		for _, d := range ds {
			if d.ID != id || d.Elm == nil {
				continue
			}
			switch d.Kind {
			case "private":
				if u, ok := d.Elm.Entities.User(id); ok {
					return u, nil
				}
			case "group":
				if c, ok := d.Elm.Entities.Chat(id); ok {
					return c, nil
				}
			default: // supergroup, channel
				if ch, ok := d.Elm.Entities.Channel(id); ok {
					return ch, nil
				}
			}
		}
		return nil, fmt.Errorf("chat with id %d not found in dialogs", id)
	}

	username := strings.TrimPrefix(ref, "@")
	res, err := cli.client.API().ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
	if err != nil {
		return nil, fmt.Errorf("resolve username %q: %w", username, err)
	}

	switch p := res.Peer.(type) {
	case *tg.PeerUser:
		for _, u := range res.Users {
			if user, ok := u.(*tg.User); ok && user.ID == p.UserID {
				return user, nil
			}
		}
	case *tg.PeerChat:
		for _, c := range res.Chats {
			if chat, ok := c.(*tg.Chat); ok && chat.ID == p.ChatID {
				return chat, nil
			}
		}
	case *tg.PeerChannel:
		for _, c := range res.Chats {
			if ch, ok := c.(*tg.Channel); ok && ch.ID == p.ChannelID {
				return ch, nil
			}
		}
	}

	return nil, fmt.Errorf("could not resolve chat %q", ref)
}
