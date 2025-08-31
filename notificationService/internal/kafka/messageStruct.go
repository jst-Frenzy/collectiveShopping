package kafka

type ProductNotify struct {
	Event       string `json:"event"`
	ProductID   int    `json:"product_id"`
	GroupID     int    `json:"group_id"`
	UserID      int    `json:"user_id"`
	IsPurchased bool   `json:"is_purchased"`
}

type GroupNotify struct {
	Event   string `json:"event"`
	Role    string `json:"role"`
	UserID  int    `json:"user_id"`
	GroupID int    `json:"group_id"`
}
