package kafka

type UserData struct {
	UserID    int    `json:"user_id"`
	UserName  string `json:"username"`
	UserEmail string `json:"user_email"`
}
