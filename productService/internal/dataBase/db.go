package dataBase

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
)

var PostgresDB *gorm.DB
var RedisDB *redis.Client

func InitPostgres() {
	dsn := os.Getenv("PRODUCT_DB_DSN")
	var err error
	if PostgresDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{}); err != nil {
		log.Fatalf("Error connection to product DB: %v", err)
	}
}

func InitRedis() {
	RedisDB = redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	ping, err := RedisDB.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	fmt.Println(ping)
}
