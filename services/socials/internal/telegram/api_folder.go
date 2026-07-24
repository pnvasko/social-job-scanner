package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

const defaultFolderID = 3

type FolderChats struct {
	FolderID    int
	Title       string
	Supergroups []*tg.Channel
	Channels    []*tg.Channel
	Groups      []*tg.Chat
	Users       []*tg.User
}

// getFolderChats resolves the peers of a custom dialog filter ("folder") into
// supergroups, broadcast channels, basic groups and users. Category flags on
// the filter (contacts, groups, broadcasts, ...) are not expanded — only
// pinned and explicitly included peers are returned.
func (cli *Client) getFolderChats(ctx context.Context, folderID int) (*FolderChats, error) {
	api := cli.client.API()

	filters, err := api.MessagesGetDialogFilters(ctx)
	if err != nil {
		return nil, fmt.Errorf("get dialog filters: %w", err)
	}

	var peers []tg.InputPeerClass
	result := &FolderChats{FolderID: folderID}
	found := false
	for _, f := range filters.Filters {
		switch flt := f.(type) {
		case *tg.DialogFilter:
			if flt.ID == folderID {
				result.Title = flt.Title.Text
				peers = append(append(peers, flt.PinnedPeers...), flt.IncludePeers...)
				found = true
			}
		case *tg.DialogFilterChatlist:
			if flt.ID == folderID {
				result.Title = flt.Title.Text
				peers = append(append(peers, flt.PinnedPeers...), flt.IncludePeers...)
				found = true
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("telegram folder %d not found", folderID)
	}

	var channelInputs []tg.InputChannelClass
	var chatIDs []int64
	var userInputs []tg.InputUserClass
	seen := make(map[peerKey]struct{})
	for _, p := range peers {
		switch peer := p.(type) {
		case *tg.InputPeerChannel:
			if _, ok := seen[peerKey{'c', peer.ChannelID}]; ok {
				continue
			}
			seen[peerKey{'c', peer.ChannelID}] = struct{}{}
			channelInputs = append(channelInputs, &tg.InputChannel{
				ChannelID:  peer.ChannelID,
				AccessHash: peer.AccessHash,
			})
		case *tg.InputPeerChat:
			if _, ok := seen[peerKey{'g', peer.ChatID}]; ok {
				continue
			}
			seen[peerKey{'g', peer.ChatID}] = struct{}{}
			chatIDs = append(chatIDs, peer.ChatID)
		case *tg.InputPeerUser:
			if _, ok := seen[peerKey{'u', peer.UserID}]; ok {
				continue
			}
			seen[peerKey{'u', peer.UserID}] = struct{}{}
			userInputs = append(userInputs, &tg.InputUser{
				UserID:     peer.UserID,
				AccessHash: peer.AccessHash,
			})
		}
	}

	if len(channelInputs) > 0 {
		chats, err := api.ChannelsGetChannels(ctx, channelInputs)
		if err != nil {
			return nil, fmt.Errorf("get folder channels: %w", err)
		}
		for _, c := range chats.GetChats() {
			ch, ok := c.(*tg.Channel)
			if !ok {
				continue
			}
			if ch.Broadcast {
				result.Channels = append(result.Channels, ch)
			} else {
				result.Supergroups = append(result.Supergroups, ch)
			}
		}
	}

	if len(chatIDs) > 0 {
		chats, err := api.MessagesGetChats(ctx, chatIDs)
		if err != nil {
			return nil, fmt.Errorf("get folder groups: %w", err)
		}
		for _, c := range chats.GetChats() {
			if chat, ok := c.(*tg.Chat); ok {
				result.Groups = append(result.Groups, chat)
			}
		}
	}

	if len(userInputs) > 0 {
		users, err := api.UsersGetUsers(ctx, userInputs)
		if err != nil {
			return nil, fmt.Errorf("get folder users: %w", err)
		}
		for _, u := range users {
			if usr, ok := u.(*tg.User); ok {
				result.Users = append(result.Users, usr)
			}
		}
	}

	return result, nil
}
