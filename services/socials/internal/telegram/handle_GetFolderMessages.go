package telegram

import (
	"socialScanner/internal/models"

	"fmt"
	"strings"
)

type FolderMessagesRequest struct {
	FolderID int
	Days     int
}

// GetFolderMessages answers the /folderMsg command: collects the messages of the
// folder's chats for the last Days days and replies with one line per message.
func (cli *Client) handleGetFolderMessages(cmd *ActionCommand) {
	req, ok := cmd.Request.Values.(*FolderMessagesRequest)
	if !ok {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("invalid request payload: %T", cmd.Request.Values)})
		return
	}

	if cli.isStatus != IDLE {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("telegram client is not ready")})
		return
	}

	msgs, err := cli.getFolderMessages(cmd.ctx, req.FolderID, req.Days)
	if err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}

	if len(msgs) == 0 {
		cmd.Reply(&CommandResponse{
			Id:   cmd.Id,
			Data: fmt.Sprintf("no messages in folder %d for the last %d day(s)", req.FolderID, req.Days),
		})
		return
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%d messages in folder %d for the last %d day(s):\n", len(msgs), req.FolderID, req.Days)
	for _, m := range msgs {
		fmt.Fprintf(&sb, "%s %s/%d: %s\n", m.Date.Format("01-02 15:04"), m.PeerKind, m.PeerID, messagePreview(m))
	}

	cmd.Reply(&CommandResponse{Id: cmd.Id, Data: sb.String()})
}

func messagePreview(m *models.TelegramMessage) string {
	text := m.Text
	if m.ServiceAction != "" {
		text = "[" + m.ServiceAction + "]"
	} else if text == "" && m.MediaType != "" {
		text = "[" + m.MediaType + "]"
	}

	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > 80 {
		text = string(runes[:80]) + "…"
	}

	return text
}
