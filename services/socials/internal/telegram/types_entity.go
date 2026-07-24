package telegram

import (
	"fmt"
	"strings"

	"socialScanner/internal/models"

	"github.com/gotd/td/tg"
)

func classifyPeer(entity any) models.PeerKind {
	switch v := entity.(type) {
	case *tg.User:
		return models.PeerUser
	case *tg.Chat:
		return models.PeerGroup
	case *tg.Channel:
		if v.Megagroup {
			return models.PeerSupergroup
		}

		if v.Broadcast {
			return models.PeerChannel
		}
	}
	return ""
}

// peerFromEntity builds a TelegramPeer and its input peer from a tg entity:
// *tg.Channel (channel or supergroup), *tg.Chat (basic group) or *tg.User.
func peerFromEntity(c any) (*models.TelegramPeer, tg.InputPeerClass, error) {
	peer := &models.TelegramPeer{Enabled: true}

	switch ch := c.(type) {
	case *tg.Channel:
		peer.Kind = models.PeerChannel
		if ch.Megagroup {
			peer.Kind = models.PeerSupergroup
		}
		peer.ID = ch.ID
		peer.AccessHash = ch.AccessHash
		peer.Title = ch.Title
		peer.Username = ch.Username
		peer.Broadcast = ch.Broadcast
		peer.Megagroup = ch.Megagroup
		peer.Forum = ch.Forum
		peer.Verified = ch.Verified
		return peer, &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash}, nil

	case *tg.Chat:
		peer.Kind = models.PeerGroup
		peer.ID = ch.ID
		peer.Title = ch.Title
		return peer, &tg.InputPeerChat{ChatID: ch.ID}, nil

	case *tg.User:
		peer.Kind = models.PeerUser
		peer.ID = ch.ID
		peer.AccessHash = ch.AccessHash
		peer.Title = strings.TrimSpace(ch.FirstName + " " + ch.LastName)
		peer.Username = ch.Username
		peer.Verified = ch.Verified
		return peer, &tg.InputPeerUser{UserID: ch.ID, AccessHash: ch.AccessHash}, nil
	}

	return nil, nil, fmt.Errorf("unsupported peer type: %T", c)
}
