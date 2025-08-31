package authorizationService

import (
	"crypto/sha1"
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/google/uuid"
	"github.com/jst-Frenzy/colectiveShopping/authorization/internal/kafka"
	"log"
	"os"
	"time"
)

const (
	accessTokenTTL  = 7 * 24 * time.Hour
	refreshTokenTTL = 7 * 24 * time.Hour
	kafkaTopicName  = "users"
)

type AuthService struct {
	repoPostgres  AuthPostgresRepository
	repoRedis     RedisRepository
	kafkaProducer kafka.Producer
}

func NewAuthService(repoPostgres AuthPostgresRepository, repoRedis RedisRepository, kafka kafka.Producer) *AuthService {
	return &AuthService{
		repoPostgres:  repoPostgres,
		repoRedis:     repoRedis,
		kafkaProducer: kafka,
	}
}

func (s *AuthService) SignUp(userInfo User) (int, error) { //регистрация
	userInfo.Password = s.generatePasswordHash(userInfo.Password)
	userID, err := s.repoPostgres.CreateUser(userInfo)
	if err != nil {
		return 0, err
	}

	userInfo.Id = userID
	if err = s.repoRedis.AddUserToCache(userInfo); err != nil {
		log.Printf("Error to add user to redis: %v", err)
	}

	userData := kafka.UserData{
		UserID:    userInfo.Id,
		UserName:  userInfo.Username,
		UserEmail: userInfo.Email,
	}

	if err = s.kafkaProducer.SendMessage(userData, kafkaTopicName); err != nil {
		log.Printf("Error to send message to Kafka: %v", err)
	}

	return userID, nil
}

func (s *AuthService) SignIn(email, password string) (*Tokens, error) {
	user, err := s.repoPostgres.GetUser(email, s.generatePasswordHash(password))
	if err != nil {
		return nil, err
	}

	if err = s.repoRedis.AddUserToCache(user); err != nil {
		log.Printf("Error to add user to redis: %v", err)
	}

	return s.createTokenPair(user.Id)
}

func (s *AuthService) RefreshTokens(refreshToken string) (*Tokens, error) {
	userID, err := s.repoPostgres.GetRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}
	if err = s.repoPostgres.DeleteRefreshToken(refreshToken); err != nil {
		return nil, err
	}
	return s.createTokenPair(userID)
}

func (s *AuthService) createTokenPair(userID int) (*Tokens, error) {
	accessToken, err := s.generateAccessToken(userID)
	if err != nil {
		return nil, err
	}

	refreshToken := uuid.New().String()
	expiresAt := time.Now().Add(refreshTokenTTL)

	if err = s.repoPostgres.SaveRefreshToken(userID, refreshToken, expiresAt); err != nil {
		return nil, err
	}

	return &Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) generateAccessToken(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &tokenClaims{
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(accessTokenTTL).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		userID,
	})
	return token.SignedString([]byte(os.Getenv("SIGNING_KEY")))
}

func (s *AuthService) generatePasswordHash(password string) string {
	hash := sha1.New()
	hash.Write([]byte(password))
	return fmt.Sprintf("%x", hash.Sum([]byte(os.Getenv("SALT"))))
}
