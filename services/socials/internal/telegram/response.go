package telegram

type GetUserResponse struct {
	UserId        int64  `json:"user_id"`
	UserName      string `json:"username"`
	Phone         string `json:"phone"`
	AccessHash    string `json:"access_hash"`
	RawAccessHash int64  `json:"raw_access_hash"`
}
