package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type PeerKind string

const (
	PeerUser       PeerKind = "user"
	PeerGroup      PeerKind = "group"
	PeerSupergroup PeerKind = "supergroup"
	PeerChannel    PeerKind = "channel"
)

type TelegramPeer struct {
	AccountID int64

	Kind PeerKind
	ID   int64

	// Required for users, channels and supergroups.
	AccessHash int64

	Title     string
	Username  string
	TgId      int64
	Broadcast bool
	Megagroup bool
	Forum     bool
	Verified  bool
	Forbidden bool

	// 0 = main, 1 = archived.
	PeerFolderID int

	LastMessageID   int
	LastMessageDate time.Time

	// Update sequence for channels and supergroups.
	ChannelPTS int

	Status       Status `json:"status"`
	Estimate     []byte
	Enabled      bool
	LastSyncedAt time.Time
}

type UpdateStatusRequest struct {
	Ids        []string
	Usernames  []string
	AccessHash []int64
	TgIds      []int64
}

func UpdateStatus(
	ctx context.Context,
	status Status,
	req *UpdateStatusRequest,
	db *sql.DB,
) error {
	if req == nil {
		return nil
	}

	// SET value first, then one OR'd IN clause per populated identifier list.
	args := []any{status}
	var clauses []string

	// database/sql does not expand a slice bound to a single "?", so each value
	// needs its own placeholder.
	addIn := func(column string, values []any) {
		if len(values) == 0 {
			return
		}
		placeholders := make([]string, len(values))
		for i := range placeholders {
			placeholders[i] = "?"
		}
		clauses = append(clauses, fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ",")))
		args = append(args, values...)
	}

	addIn("id", toAnySlice(req.Ids))
	addIn("username", toAnySlice(req.Usernames))
	addIn("access_hash", toAnySlice(req.AccessHash))
	addIn("tg_id", toAnySlice(req.TgIds))

	// Refuse a WHERE-less update: with no identifiers it would rewrite the
	// status of every peer in the table.
	if len(clauses) == 0 {
		return fmt.Errorf("update peers status: no identifiers provided")
	}

	query := fmt.Sprintf("UPDATE peers SET status = ? WHERE %s;", strings.Join(clauses, " OR "))
	if _, err := db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("update peers status: %w", err)
	}

	return nil
}

func toAnySlice[T any](values []T) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}
