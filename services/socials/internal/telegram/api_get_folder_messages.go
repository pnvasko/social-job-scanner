package telegram

import (
	"socialScanner/internal/models"

	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gotd/td/tg"
)

// getFolderMessages collects messages of the last `day` days from every channel,
// supergroup and basic group of the dialog folder `folderID`.
func (cli *Client) getFolderMessages(ctx context.Context, folderID int, day int) ([]*models.TelegramMessage, error) {
	chs, err := cli.getFolderChats(ctx, folderID)
	if err != nil {
		return nil, fmt.Errorf("get folder %d chats: %w", folderID, err)
	}

	var result []*models.TelegramMessage

	collect := func(c any, title string) error {
		msgs, err := cli.getPeerMessages(ctx, c, day)
		if err != nil {
			return fmt.Errorf("chat %q: %w", title, err)
		}
		result = append(result, msgs...)
		return nil
	}

	for _, ch := range chs.Channels {
		if err := collect(ch, ch.Title); err != nil {
			return nil, err
		}
	}
	for _, ch := range chs.Supergroups {
		if err := collect(ch, ch.Title); err != nil {
			return nil, err
		}
	}
	for _, ch := range chs.Groups {
		if err := collect(ch, ch.Title); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func (cli *Client) convertMessage(accountID int64, peerKind models.PeerKind, peerID int64, msg tg.NotEmptyMessage) *models.TelegramMessage {
	switch m := msg.(type) {
	case *tg.Message:
		out := &models.TelegramMessage{
			AccountID: accountID,
			PeerKind:  peerKind,
			PeerID:    peerID,
			MessageID: m.ID,
			Date:      time.Unix(int64(m.Date), 0),
			Text:      m.Message,
			GroupedID: m.GroupedID,
			Views:     m.Views,
			Forwards:  m.Forwards,
		}

		out.SenderKind, out.SenderID = classifySender(m.FromID, peerKind, peerID)

		if m.EditDate != 0 {
			t := time.Unix(int64(m.EditDate), 0)
			out.EditDate = &t
		}

		if replies, ok := m.GetReplies(); ok {
			out.Replies = replies.Replies
		}

		if replyTo, ok := m.GetReplyTo(); ok {
			if h, ok := replyTo.(*tg.MessageReplyHeader); ok {
				out.ReplyToMessageID, _ = h.GetReplyToMsgID()
				out.TopicID, _ = h.GetReplyToTopID()
			}
		}

		if media, ok := m.GetMedia(); ok {
			out.MediaType, out.MediaID = classifyMedia(media)
		}

		if raw, err := json.Marshal(m); err == nil {
			out.RawJSON = raw
		}

		return out

	case *tg.MessageService:
		out := &models.TelegramMessage{
			AccountID:     accountID,
			PeerKind:      peerKind,
			PeerID:        peerID,
			MessageID:     m.ID,
			Date:          time.Unix(int64(m.Date), 0),
			ServiceAction: m.Action.TypeName(),
		}

		out.SenderKind, out.SenderID = classifySender(m.FromID, peerKind, peerID)

		if raw, err := json.Marshal(m); err == nil {
			out.RawJSON = raw
		}

		return out
	}

	cli.logger.Ctx(cli.ctx).Sugar().Errorf("unexpected message type: %T", msg)
	return nil
}

// classifySender resolves the message author. FromID is empty for plain
// channel posts and anonymous senders; the peer itself is the author then.
func classifySender(from tg.PeerClass, peerKind models.PeerKind, peerID int64) (models.PeerKind, int64) {
	switch p := from.(type) {
	case *tg.PeerUser:
		return models.PeerUser, p.UserID
	case *tg.PeerChat:
		return models.PeerGroup, p.ChatID
	case *tg.PeerChannel:
		return models.PeerChannel, p.ChannelID
	}

	return peerKind, peerID
}

func classifyMedia(media tg.MessageMediaClass) (mediaType string, mediaID string) {
	switch md := media.(type) {
	case *tg.MessageMediaPhoto:
		if photo, ok := md.GetPhoto(); ok {
			if p, ok := photo.(*tg.Photo); ok {
				return "photo", strconv.FormatInt(p.ID, 10)
			}
		}
		return "photo", ""

	case *tg.MessageMediaDocument:
		if doc, ok := md.GetDocument(); ok {
			if d, ok := doc.(*tg.Document); ok {
				return "document", strconv.FormatInt(d.ID, 10)
			}
		}
		return "document", ""

	case *tg.MessageMediaWebPage:
		return "webpage", ""

	case *tg.MessageMediaEmpty:
		return "", ""
	}

	return media.TypeName(), ""
}
