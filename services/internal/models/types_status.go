package models

import (
	"strings"
)

type Status string

const (
	Incoming    Status = "incoming"
	Recommended Status = "recommended"
	Review      Status = "review"
	Pending     Status = "pending"
	Approved    Status = "approved"
	Rejected    Status = "rejected"
	Closed      Status = "closed"
)

var allowedStatuses = map[Status]bool{
	Incoming:    true,
	Recommended: true,
	Review:      true,
	Pending:     true,
	Approved:    true,
	Rejected:    true,
	Closed:      true,
}

func IsStatusAllowed(s string) bool {
	st, ok := allowedStatuses[Status(strings.ToLower(s))]
	if !ok {
		return false
	}

	return st
}
