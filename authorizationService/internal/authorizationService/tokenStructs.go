package authorizationService

import (
	"github.com/dgrijalva/jwt-go"
	"time"
)

type tokenClaims struct {
	jwt.StandardClaims
	UserId int `json:"userId"`
}

type Tokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type RefreshToken struct {
	UserId    int    `gorm:"index"`
	Token     string `gorm:"unique"`
	ExpiresAt time.Time
}

type RequestToken struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}
