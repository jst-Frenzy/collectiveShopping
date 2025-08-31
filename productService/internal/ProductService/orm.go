package ProductService

type Product struct {
	Id          int    `json:"id"`
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`
}

type ProductToGroup struct {
	GroupID     int  `json:"group_id" validate:"required"`
	ProductID   int  `json:"product_id" validate:"required"`
	IsPurchased bool `json:"is_purchased"`
}
