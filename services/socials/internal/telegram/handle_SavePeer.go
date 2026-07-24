package telegram

import "fmt"

type SavePeerRequest struct {
	// Chat is a @username, username or numeric peer id.
	Chat string
}

// handleSavePeer resolves a single peer by username (or id) and upserts its
// channel/chat definition into the peers table.
func (cli *Client) handleSavePeer(cmd *ActionCommand) {
	req, ok := cmd.Request.Values.(*SavePeerRequest)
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

	peer, _, err := peerFromEntity(entity)
	if err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}
	if cli.admin != nil {
		peer.AccountID = cli.admin.UserID
	}

	if err := cli.savePeer(cmd.ctx, peer); err != nil {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: err})
		return
	}

	cmd.Reply(&CommandResponse{
		Id:   cmd.Id,
		Data: fmt.Sprintf("saved %s %q id=%d (@%s)", peer.Kind, peer.Title, peer.ID, peer.Username),
	})
}
