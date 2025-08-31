package ProductService

import (
	"context"
	"github.com/redis/go-redis/v9"
	"strconv"
)

const NoTTL = -1

type RedisRepository interface {
	AddProductToRedis(product *Product) error
	DeleteProductFromRedis(productID int) error
}

type redisRepository struct {
	db  *redis.Client
	ctx context.Context
}

func NewRedisRepository(db *redis.Client) *redisRepository {
	return &redisRepository{
		db:  db,
		ctx: context.Background(),
	}
}

func (r *redisRepository) AddProductToRedis(product *Product) error {
	key := "product:" + strconv.Itoa(product.Id)
	if err := r.db.Set(r.ctx, key, product.Name, NoTTL).Err(); err != nil {
		return err
	}
	return nil
}

func (r *redisRepository) DeleteProductFromRedis(productID int) error {
	key := "product:" + strconv.Itoa(productID)
	if err := r.db.Del(r.ctx, key).Err(); err != nil {
		return err
	}
	return nil
}
