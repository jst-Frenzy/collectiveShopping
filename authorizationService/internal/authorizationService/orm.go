package authorizationService

type User struct {
	Id       int    `json:"id" db:"id"`
	Username string `json:"username" validate:"required"`
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type SignInData struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}
