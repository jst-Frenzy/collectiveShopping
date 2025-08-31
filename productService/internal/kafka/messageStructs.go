package kafka

type GroupCache struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type ProductNotify struct {
	Event       string `json:"event"`
	ProductID   int    `json:"product_id"`
	GroupID     int    `json:"group_id"`
	UserID      int    `json:"user_id"`
	IsPurchased bool   `json:"is_purchased"`
}
