package telegram

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gofrs/uuid"
)

type BaseResponse struct {
	Id    string      `json:"id"`
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}

type ActionType int32

const (
	SendMessage ActionType = iota
	GetUserByUsername
	GetUserByPhone
	ListFolder
	GetFolderMessages
	GetChatMessages
	SaveFolderChats
	SaveChatMessages
	SavePeer
	Ping
)

type CommandRequest struct {
	Id         *string
	Asynchrone bool
	UserId     int64
	AccessHash string
	Username   string
	Phone      string
	Email      string
	Data       []byte
	Values     interface{}
}

type CommandResponse struct {
	Id    string      `json:"id"`
	Data  interface{} `json:"data"`
	Error error       `json:"error"`
}

type ActionCommand struct {
	ctx      context.Context
	cancel   context.CancelFunc
	closed   uint32
	Id       string
	Action   ActionType
	Request  *CommandRequest
	Response chan *CommandResponse
}

func NewActionCommand(ctx context.Context, action ActionType, request *CommandRequest, timeout int64) *ActionCommand {
	cmd := &ActionCommand{
		Action:   action,
		Request:  request,
		Response: make(chan *CommandResponse),
	}

	if request.Id == nil {
		cmd.Id = uuid.Must(uuid.NewV4()).String()
	} else {
		cmd.Id = *request.Id
	}

	cmd.ctx, cmd.cancel = context.WithTimeout(ctx, time.Duration(timeout)*time.Second)

	go func() {
		select {
		case <-cmd.ctx.Done():
			if cmd.ctx.Err() != nil && !errors.Is(cmd.ctx.Err(), context.Canceled) {
				var msg CommandResponse
				if errors.Is(cmd.ctx.Err(), context.DeadlineExceeded) {
					msg.Error = fmt.Errorf("deadline exceeded")
				} else {
					msg.Error = fmt.Errorf("unhandler error")
				}
				cmd.Response <- &msg
			}
			return
		}
	}()

	return cmd
}

func (cmd *ActionCommand) Error() error {
	return cmd.ctx.Err()
}

// Reply delivers the response to the waiting side, or drops it if the
// command already timed out or was closed. Executors must use this instead
// of writing to Response directly.
func (cmd *ActionCommand) Reply(resp *CommandResponse) {
	select {
	case cmd.Response <- resp:
	case <-cmd.ctx.Done():
	}
}

func (cmd *ActionCommand) Close() {
	if !atomic.CompareAndSwapUint32(&cmd.closed, 0, 1) {
		return
	}
	// Response is left open on purpose: a late executor Reply must not panic
	// on a closed channel; it aborts via the cancelled context instead.
	cmd.cancel()
}
