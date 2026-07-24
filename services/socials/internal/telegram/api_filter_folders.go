package telegram

import (
	"time"

	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
)

type FilteredDialog struct {
	Dialog *dialogs.Elem
	Pinned bool
}

func filterRegularFolder(
	folder *tg.DialogFilter,
	allDialogs []DialogInfo,
) []FilteredDialog {
	pinnedPeers := peerSet(folder.PinnedPeers)
	includedPeers := peerSet(folder.IncludePeers)
	excludedPeers := peerSet(folder.ExcludePeers)

	now := time.Now().Unix()

	result := make([]FilteredDialog, 0)

	for _, d := range allDialogs {
		elem := d.Elm
		key, ok := inputPeerKey(elem.Peer)
		if !ok {
			// Deleted, forbidden, unresolved, or special dialog.
			continue
		}

		// Explicitly excluded always wins.
		if containsPeer(excludedPeers, key) {
			continue
		}

		pinned := containsPeer(pinnedPeers, key)

		// Pinned and explicitly included peers are "always included".
		if pinned || containsPeer(includedPeers, key) {
			result = append(result, FilteredDialog{
				Dialog: elem,
				Pinned: pinned,
			})
			continue
		}

		dialog, ok := elem.Dialog.(*tg.Dialog)
		if !ok {
			continue
		}

		if !matchesFolderCategory(folder, elem) {
			continue
		}

		if folder.ExcludeArchived && dialog.FolderID == 1 {
			continue
		}

		if folder.ExcludeRead &&
			dialog.UnreadCount == 0 &&
			!dialog.UnreadMark {
			continue
		}

		if folder.ExcludeMuted && dialogMuted(dialog, now) {
			continue
		}

		result = append(result, FilteredDialog{
			Dialog: elem,
			Pinned: false,
		})
	}

	return result
}

func filterSharedFolder(
	folder *tg.DialogFilterChatlist,
	allDialogs []DialogInfo,
) []FilteredDialog {
	pinnedPeers := peerSet(folder.PinnedPeers)
	includedPeers := peerSet(folder.IncludePeers)
	result := make([]FilteredDialog, 0)

	for _, d := range allDialogs {
		elem := d.Elm
		key, ok := inputPeerKey(elem.Peer)
		if !ok {
			continue
		}

		pinned := containsPeer(pinnedPeers, key)

		if !pinned && !containsPeer(includedPeers, key) {
			continue
		}

		result = append(result, FilteredDialog{
			Dialog: elem,
			Pinned: pinned,
		})
	}

	return result
}

type peerKey struct {
	kind uint8
	id   int64
}

const (
	peerKindUser peerKeyKind = iota + 1
	peerKindChat
	peerKindChannel
)

type peerKeyKind = uint8

func inputPeerKey(peer tg.InputPeerClass) (peerKey, bool) {
	switch p := peer.(type) {
	case *tg.InputPeerUser:
		return peerKey{
			kind: peerKindUser,
			id:   p.UserID,
		}, true

	case *tg.InputPeerChat:
		return peerKey{
			kind: peerKindChat,
			id:   p.ChatID,
		}, true

	case *tg.InputPeerChannel:
		return peerKey{
			kind: peerKindChannel,
			id:   p.ChannelID,
		}, true

	default:
		return peerKey{}, false
	}
}
func peerSet(peers []tg.InputPeerClass) map[peerKey]struct{} {
	result := make(map[peerKey]struct{}, len(peers))

	for _, peer := range peers {
		key, ok := inputPeerKey(peer)
		if !ok {
			continue
		}

		result[key] = struct{}{}
	}

	return result
}

func containsPeer(
	set map[peerKey]struct{},
	key peerKey,
) bool {
	_, ok := set[key]
	return ok
}

func dialogMuted(
	dialog *tg.Dialog,
	nowUnix int64,
) bool {
	muteUntil, ok := dialog.NotifySettings.GetMuteUntil()
	if !ok {
		return false
	}

	return int64(muteUntil) > nowUnix
}

func matchesFolderCategory(
	folder *tg.DialogFilter,
	elem *dialogs.Elem,
) bool {
	switch peer := elem.Peer.(type) {
	case *tg.InputPeerUser:
		user, ok := elem.Entities.User(peer.UserID)
		if !ok {
			return false
		}

		switch {
		case user.Bot:
			return folder.Bots

		case user.Contact:
			return folder.Contacts

		default:
			return folder.NonContacts
		}

	case *tg.InputPeerChat:
		// Legacy/basic Telegram group.
		return folder.Groups

	case *tg.InputPeerChannel:
		channel, ok := elem.Entities.Channel(peer.ChannelID)
		if !ok {
			return false
		}

		switch {
		case channel.Megagroup:
			// Supergroup.
			return folder.Groups

		case channel.Broadcast:
			// Broadcast channel.
			return folder.Broadcasts

		default:
			return false
		}

	default:
		return false
	}
}
