package kafka

type UserCache struct {
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	UserEmail string `json:"user_email"`
}

type GroupCache struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type UserNotify struct {
	Event   string `json:"event"`
	Role    string `json:"role"`
	UserID  int    `json:"user_id"`
	GroupID int    `json:"group_id"`
}
