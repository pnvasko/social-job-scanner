package telegram

import (
	"fmt"
	"strconv"
	"strings"
)

// handleListFolder answers the /listFolder command: with an empty argument it
// lists channels and supergroups from all dialogs, with a numeric argument it
// lists the chats of that dialog folder.
func (cli *Client) handleListFolder(cmd *ActionCommand) {
	arg, _ := cmd.Request.Values.(string)

	if cli.isStatus != IDLE {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("telegram client is not ready")})
		return
	}

	var lines []string
	add := func(n int, kind string, id int64, title, username string) {
		if username != "" {
			lines = append(lines, fmt.Sprintf("%d. %s: %s [%d] (@%s)", n, kind, title, id, username))
		} else {
			lines = append(lines, fmt.Sprintf("%d. %s: %s [%d]", n, kind, title, id))
		}
	}

	scope := "all dialogs"
	i := 1
	if arg == "" {
		ds, err := cli.collectDialogs(cmd.ctx, nil)
		if err != nil {
			cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
			return
		}

		for _, d := range ds {
			if d.Kind == "channel" || d.Kind == "supergroup" {
				add(i, d.Kind, d.ID, d.Title, "")
				i++
			}
		}
	} else {
		folderID, err := strconv.Atoi(arg)
		if err != nil {
			cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("invalid folder id %q", arg)})
			return
		}
		chs, err := cli.getFolderChats(cmd.ctx, folderID)
		if err != nil {
			cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
			return
		}
		scope = fmt.Sprintf("folder %d %q", folderID, chs.Title)
		for _, ch := range chs.Channels {
			add(i, "channel", ch.ID, ch.Title, ch.Username)
			i++
		}
		for _, ch := range chs.Supergroups {
			add(i, "supergroup", ch.ID, ch.Title, ch.Username)
			i++
		}
		for _, ch := range chs.Groups {
			add(i, "group", ch.ID, ch.Title, "")
			i++
		}
		for _, ch := range chs.Users {
			add(i, "user", ch.ID, ch.FirstName+" "+ch.LastName, ch.Username)
			i++
		}
	}

	resp := &CommandResponse{Id: cmd.Id}
	if len(lines) == 0 {
		resp.Data = fmt.Sprintf("no channels found in %s", scope)
	} else {
		resp.Data = strings.Join(lines, "\n")
	}

	cmd.Reply(resp)
}
