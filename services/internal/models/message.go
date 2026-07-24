package models

import "time"

type TelegramMessage struct {
	AccountID int64

	PeerKind  PeerKind
	PeerID    int64
	MessageID int

	SenderKind PeerKind
	SenderID   int64

	Date     time.Time
	EditDate *time.Time

	Text string

	ReplyToMessageID int
	TopicID          int
	GroupedID        int64

	Views    int
	Forwards int
	Replies  int

	MediaType string
	MediaID   string

	ServiceAction string
	Deleted       bool

	RawJSON []byte

	Status Status // telegram message status, not system

	NormalizedText string
	TextHash       uint64
	Simhash        uint64
	Embedding      []byte
	Duplicate      int
	DuplicateOf    string
	DuplicateType  string
}
