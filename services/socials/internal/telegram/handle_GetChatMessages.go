package telegram

import (
	"fmt"
	"socialScanner/internal/models"
	"strings"
)

type ChatMessagesRequest struct {
	// Chat is a numeric peer id or a @username.
	Chat   string
	Days   int
	Status *models.Status
}

// /chatMsg 1582627575 /chatMsg @runello_rus_python
// GetChatMessages answers the /chatMsg command: resolves the chat by id or
// username and replies with its messages of the last Days days.
func (cli *Client) handleGetChatMessages(cmd *ActionCommand) {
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

	if len(msgs) == 0 {
		cmd.Reply(&CommandResponse{
			Id:   cmd.Id,
			Data: fmt.Sprintf("no messages in chat %q for the last %d day(s)", req.Chat, req.Days),
		})
		return
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%d messages in chat %q for the last %d day(s):\n", len(msgs), req.Chat, req.Days)
	for _, m := range msgs {
		fmt.Fprintf(&sb, "%s %s/%d: %s\n", m.Date.Format("01-02 15:04"), m.PeerKind, m.PeerID, messagePreview(m))
	}

	cmd.Reply(&CommandResponse{Id: cmd.Id, Data: sb.String()})
}
