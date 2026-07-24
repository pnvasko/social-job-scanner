package analyzer

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gofrs/uuid"
)

type Type int32

const (
	EstimateMessage Type = iota
	EstimateChannel
	EstimateJobMatch // OpenAI job/candidate match, see Analyzer.EstimateJob
)

type Request struct {
	Id     *string
	Data   string
	Prompt string
	Values interface{}
}

type Response struct {
	Id    string      `json:"id"`
	Data  interface{} `json:"data"`
	Error error       `json:"error"`
}

type Command struct {
	ctx      context.Context
	cancel   context.CancelFunc
	closed   uint32
	Id       string
	Action   Type
	Request  *Request
	Response chan *Response
}

func NewCommand(ctx context.Context, action Type, request *Request, timeout int64) *Command {
	cmd := &Command{
		Action:   action,
		Request:  request,
		Response: make(chan *Response),
	}

	if request.Id == nil {
		cmd.Id = uuid.Must(uuid.NewV4()).String()
	} else {
		cmd.Id = *request.Id
	}

	cmd.ctx, cmd.cancel = context.WithTimeout(ctx, time.Duration(timeout)*time.Second)

	// watchdog: answer with an error when the deadline expires before Reply
	go func() {
		<-cmd.ctx.Done()
		if cmd.ctx.Err() == nil || errors.Is(cmd.ctx.Err(), context.Canceled) {
			return
		}

		var msg Response
		msg.Id = cmd.Id
		if errors.Is(cmd.ctx.Err(), context.DeadlineExceeded) {
			msg.Error = fmt.Errorf("deadline exceeded")
		} else {
			msg.Error = fmt.Errorf("unhandled error")
		}
		cmd.Response <- &msg
	}()

	return cmd
}

func (cmd *Command) Error() error {
	return cmd.ctx.Err()
}

// Reply delivers the response to the waiting side, or drops it if the
// command already timed out or was closed. Executors must use this instead
// of writing to Response directly.
func (cmd *Command) Reply(resp *Response) {
	select {
	case cmd.Response <- resp:
	case <-cmd.ctx.Done():
	}
}

func (cmd *Command) Close() {
	if !atomic.CompareAndSwapUint32(&cmd.closed, 0, 1) {
		return
	}
	// Response is left open on purpose: a late executor Reply must not panic
	// on a closed channel; it aborts via the cancelled context instead.
	cmd.cancel()
}
