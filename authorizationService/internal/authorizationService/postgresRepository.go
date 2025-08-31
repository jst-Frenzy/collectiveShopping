package authorizationService

import (
	"gorm.io/gorm"
	"time"
)

type AuthPostgresRepository interface {
	CreateUser(userInfo User) (int, error)
	GetUser(emailUser, password string) (User, error)
	SaveRefreshToken(userId int, token string, expiresAt time.Time) error
	GetRefreshToken(token string) (int, error)
	DeleteRefreshToken(token string) error
}

type authPostgresRepository struct {
	db *gorm.DB
}

func NewAuthPostgresRepository(db *gorm.DB) *authPostgresRepository {
	return &authPostgresRepository{db: db}
}

func (a *authPostgresRepository) CreateUser(userInfo User) (int, error) {
	var err error
	if err = a.db.Create(&userInfo).Error; err != nil {
		return 0, err
	}
	return userInfo.Id, err
}

func (a *authPostgresRepository) GetUser(emailUser, password string) (User, error) {
	var err error
	var foundUser User
	if err = a.db.Where("email = ? AND password = ?", emailUser, password).First(&foundUser).Error; err != nil {
		return User{}, err
	}
	return foundUser, nil
}

func (a *authPostgresRepository) SaveRefreshToken(userId int, token string, expiresAt time.Time) error {
	refreshToken := RefreshToken{
		UserId:    userId,
		Token:     token,
		ExpiresAt: expiresAt,
	}

	return a.db.Table("refresh_tokens").Create(refreshToken).Error
}

func (a *authPostgresRepository) GetRefreshToken(token string) (int, error) {
	var refreshToken RefreshToken
	if err := a.db.Table("refresh_tokens").Where("token = ? AND expires_at > NOW()", token).First(&refreshToken).Error; err != nil {
		return 0, err
	}
	return refreshToken.UserId, nil
}

func (a *authPostgresRepository) DeleteRefreshToken(token string) error {
	if err := a.db.Table("refresh_tokens").Where("token = ?", token).Delete(&RefreshToken{}); err != nil {
		return err.Error
	}
	return nil
}
