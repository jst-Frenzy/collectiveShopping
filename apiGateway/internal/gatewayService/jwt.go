package gatewayService

import (
	"errors"
	"github.com/dgrijalva/jwt-go"
)

type GatewayService struct {
	signingKey string
}

func NewGatewayService(signingKey string) *GatewayService {
	return &GatewayService{signingKey: signingKey}
}

type tokenClaims struct {
	jwt.StandardClaims
	UserId int `json:"userId"`
}

func (s *GatewayService) ParseToken(accessToken string) (int, error) {
	token, err := jwt.ParseWithClaims(accessToken, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(s.signingKey), nil
	})

	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok {
		return 0, errors.New("token claims aren't of type *tokenClaims")
	}

	return claims.UserId, nil
}
