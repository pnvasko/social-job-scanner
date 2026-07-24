package models

import (
	"time"

	"github.com/gofrs/uuid"
)

type MessageEstimate struct {
	MessageId     uuid.UUID     `json:"message_id"`
	Priority      string        `json:"priority"`
	Reason        string        `json:"reason"`
	MatchedStack  []interface{} `json:"matched_stack"`
	DetectedRole  string        `json:"detected_role"`
	DetectedLevel string        `json:"detected_level"`
	IsSpam        bool          `json:"is_spam"`
	Status        Status        `json:"status"`
	Result        []byte        `json:"result"`
	EstimatedAt   time.Time     `json:"estimated_at"`
}
