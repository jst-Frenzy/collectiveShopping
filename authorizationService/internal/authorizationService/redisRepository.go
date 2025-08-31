package authorizationService

import (
	"context"
	"github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

const userInfoTTL = 1 * time.Hour

type RedisRepository interface {
	AddUserToCache(userInfo User) error
}

type redisRepository struct {
	db  *redis.Client
	ctx context.Context
}

func NewRedisRepository(redisCli *redis.Client) *redisRepository {
	return &redisRepository{
		db:  redisCli,
		ctx: context.Background(),
	}
}

func (r *redisRepository) AddUserToCache(data User) error {
	key := "user:" + strconv.Itoa(data.Id)

	userData := map[string]interface{}{
		"name":  data.Username,
		"email": data.Email,
	}

	err := r.db.HMSet(r.ctx, key, userData).Err()
	if err != nil {
		return err
	}
	return r.db.Expire(r.ctx, key, userInfoTTL).Err()
}
