package telegram

import (
	"fmt"
	"strings"
)

type SaveFolderChatsRequest struct {
	FolderID int
}

// handleSaveFolderChats answers the /saveFolderChats command: stores every
// chat of the dialog folder in the peers table.
func (cli *Client) handleSaveFolderChats(cmd *ActionCommand) {
	req, ok := cmd.Request.Values.(*SaveFolderChatsRequest)
	if !ok {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("invalid request payload: %T", cmd.Request.Values)})
		return
	}

	if cli.isStatus != IDLE {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("telegram client is not ready")})
		return
	}

	chs, err := cli.getFolderChats(cmd.ctx, req.FolderID)
	if err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}

	var accountID int64
	if cli.admin != nil {
		accountID = cli.admin.UserID
	}

	saved := 0
	var failed []string
	save := func(c any) {
		peer, _, err := peerFromEntity(c)
		if err != nil {
			failed = append(failed, err.Error())
			return
		}
		peer.AccountID = accountID
		if err := cli.savePeer(cmd.ctx, peer); err != nil {
			failed = append(failed, fmt.Sprintf("%s %d %q: %v", peer.Kind, peer.ID, peer.Title, err))
			return
		}
		saved++
	}

	for _, ch := range chs.Channels {
		save(ch)
	}
	for _, ch := range chs.Supergroups {
		save(ch)
	}
	for _, ch := range chs.Groups {
		save(ch)
	}
	for _, ch := range chs.Users {
		save(ch)
	}

	text := fmt.Sprintf("saved %d chats of folder %d %q", saved, req.FolderID, chs.Title)
	if len(failed) > 0 {
		text += fmt.Sprintf("\nfailed %d:\n%s", len(failed), strings.Join(failed, "\n"))
	}

	cmd.Reply(&CommandResponse{Id: cmd.Id, Data: text})
}
