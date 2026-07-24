package telegram

import (
	"fmt"
	"socialScanner/internal/models"
)

// handleSaveChatMessages answers the /saveChatMsgs command: resolves the chat
// by id or username, fetches its messages of the last Days days and upserts
// them into the messages table.
func (cli *Client) handleSaveChatMessages(cmd *ActionCommand) {
	req, ok := cmd.Request.Values.(*ChatMessagesRequest)
	if !ok {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("invalid request payload: %T", cmd.Request.Values)})
		return
	}

	if cli.isStatus != IDLE {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("telegram client is not ready")})
		return
	}

	entity, err := cli.resolvePeer(cmd.ctx, req.Chat)
	if err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}

	msgs, err := cli.getPeerMessages(cmd.ctx, entity, req.Days)
	if err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}
	status := models.Incoming
	if req.Status != nil {
		status = *req.Status
	}

	for _, m := range msgs {
		m.Status = status
	}

	saved, err := cli.saveMessages(cmd.ctx, msgs)
	if err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}

	cmd.Reply(&CommandResponse{
		Id:   cmd.Id,
		Data: fmt.Sprintf("saved %d messages of chat %q for the last %d day(s)", saved, req.Chat, req.Days),
	})
}
