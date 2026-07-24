package analyzer

import "fmt"

// estimateMaxTokens caps the verdict. The grammar bounds the content, so this
// only needs to exceed the grammar's worst-case path (reason 160 + role 40
// chars + structure); unused budget costs nothing.
const estimateMaxTokens = 256

// handleEstimateMessage answers the EstimateMessage command: sends the message
// text from Request.Data to the local llm and replies with its verdict.
// Request.Prompt overrides the default EstimateJob system prompt.
func (a *Analyzer) handleEstimateMessage(cmd *Command) {
	if a.isStatus != IDLE {
		cmd.Reply(&Response{Id: cmd.Id, Error: fmt.Errorf("analyzer is not ready")})
		return
	}

	if cmd.Request.Data == "" {
		cmd.Reply(&Response{Id: cmd.Id, Error: fmt.Errorf("empty message text")})
		return
	}

	prompt := cmd.Request.Prompt
	if prompt == "" {
		prompt = EstimateJob
	}

	answer, err := a.chatCompletion(cmd.ctx, prompt, cmd.Request.Data, EstimateJobGrammar, new(0.0), new(estimateMaxTokens))
	if err != nil {
		cmd.Reply(&Response{Id: cmd.Id, Error: err})
		return
	}

	cmd.Reply(&Response{Id: cmd.Id, Data: answer})
}
