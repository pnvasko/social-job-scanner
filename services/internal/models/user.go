package models

import "time"

type TelegramUser struct {
	AccountID  int64
	ID         int64
	AccessHash int64

	FirstName string
	LastName  string
	Username  string

	Bot      bool
	Contact  bool
	Deleted  bool
	Verified bool

	UpdatedAt time.Time
}
