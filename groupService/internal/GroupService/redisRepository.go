package GroupService

import (
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

const (
	noTTL       = -1
	userInfoTTL = 24 * time.Hour
)

type RedisRepository interface {
	CreateGroup(data GroupRedis) error
	AddMember(groupId int, data UserInfo) error
	DeleteMember(groupID, memberID int) error
	GetUserInfo(userID int) (UserInfo, error)
	AddUserToCache(data UserInfo) error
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

func (r *redisRepository) CreateGroup(data GroupRedis) error {
	key := "group:" + strconv.Itoa(data.ID)

	redisData := map[string]interface{}{
		"name": data.Name,
	}

	memberData := map[string]interface{}{
		"username":   data.Member.Name,
		"user_email": data.Member.Email,
	}

	member, err := json.Marshal(memberData)
	if err != nil {
		return err
	}

	redisData["member:"+strconv.Itoa(data.Member.Id)] = member

	if err = r.db.HMSet(r.ctx, key, redisData).Err(); err != nil {
		return err
	}

	return nil
}

func (r *redisRepository) AddMember(groupId int, data UserInfo) error {
	key := "group:" + strconv.Itoa(groupId)
	memberKey := "member:" + strconv.Itoa(data.Id)

	userData := map[string]interface{}{
		"username":   data.Name,
		"user_email": data.Email,
	}

	redisData, err := json.Marshal(userData)
	if err != nil {
		return err
	}

	return r.db.HSet(r.ctx, key, memberKey, redisData).Err()
}

func (r *redisRepository) DeleteMember(groupID, memberID int) error {
	key := "group:" + strconv.Itoa(groupID)
	memberKey := "member:" + strconv.Itoa(memberID)

	if err := r.db.HDel(r.ctx, key, memberKey).Err(); err != nil {
		return err
	}
	return nil
}

func (r *redisRepository) GetUserInfo(userID int) (UserInfo, error) {
	key := "user:" + strconv.Itoa(userID)

	result, err := r.db.HGetAll(r.ctx, key).Result()
	if err != nil {
		return UserInfo{}, err
	}

	if len(result) == 0 {
		return UserInfo{}, redis.Nil
	}

	userInfo := UserInfo{
		Id:    userID,
		Name:  result["name"],
		Email: result["email"],
	}

	return userInfo, nil
}

func (r *redisRepository) AddUserToCache(data UserInfo) error {
	key := "user:" + strconv.Itoa(data.Id)

	userData := map[string]interface{}{
		"name":  data.Name,
		"email": data.Email,
	}

	err := r.db.HMSet(r.ctx, key, userData).Err()
	if err != nil {
		return err
	}
	return r.db.Expire(r.ctx, key, userInfoTTL).Err()
}
