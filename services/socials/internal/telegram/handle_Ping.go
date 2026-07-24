package telegram

import "fmt"

// handlePing is a cheap readiness probe: it replies with an error until the
// client has finished logging in (isStatus == IDLE). Callers use it to wait
// for the client before sending real commands.
func (cli *Client) handlePing(cmd *ActionCommand) {
	if cli.isStatus != IDLE {
		cmd.Reply(&CommandResponse{Id: cmd.Id, Error: fmt.Errorf("telegram client is not ready")})
		return
	}
	cmd.Reply(&CommandResponse{Id: cmd.Id, Data: "ready"})
}
