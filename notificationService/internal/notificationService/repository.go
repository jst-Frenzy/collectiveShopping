package notificationService

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"strconv"
	"strings"
)

type Repository interface {
	GetProductName(id int) (string, error)
	GetUserName(id int) (string, error)
	GetGroupData(groupId, userId int) (string, []string, error)
	GetGroupName(groupId, userId int) (string, string, error)
}

type repository struct {
	db  *redis.Client
	ctx context.Context
}

func NewRepository(db *redis.Client) *repository {
	return &repository{
		db:  db,
		ctx: context.Background(),
	}
}

func (r *repository) GetProductName(id int) (string, error) {
	key := "product:" + strconv.Itoa(id)
	name, err := r.db.Get(r.ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", nil
		}
		return "", err
	}
	return name, nil
}

func (r *repository) GetUserName(id int) (string, error) {
	key := "user" + strconv.Itoa(id)
	name, err := r.db.Get(r.ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", nil
		}
		return "", err
	}
	return name, nil
}

func (r *repository) GetGroupData(groupId, userId int) (string, []string, error) {
	groupKey := "group:" + strconv.Itoa(groupId)

	result, err := r.db.HGetAll(r.ctx, groupKey).Result()
	if err != nil {
		return "", nil, err
	}

	groupName, exists := result["name"]
	if !exists {
		return "", nil, errors.New("group name not found")
	}

	var emails []string
	for field, value := range result {
		if strings.HasSuffix(field, ":"+strconv.Itoa(userId)) {
			continue
		}
		if strings.HasPrefix(field, "member:") {
			var userInfo memberData

			if err = json.Unmarshal([]byte(value), &userInfo); err != nil {
				continue
			}

			if userInfo.UserEmail != "" {
				emails = append(emails, userInfo.UserEmail)
			}
		}
	}
	return groupName, emails, nil
}

func (r *repository) GetGroupName(groupId, userId int) (string, string, error) {
	groupKey := "group:" + strconv.Itoa(groupId)
	userKey := "user:" + strconv.Itoa(userId)

	groupName, err := r.db.HGet(r.ctx, groupKey, "name").Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", "", errors.New("group not found")
		}
		return "", "", err
	}

	memberBytes, err := r.db.HGet(r.ctx, groupKey, userKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return groupName, "", errors.New("user not found in group")
		}
		return "", "", err
	}

	var userInfo memberData
	if err = json.Unmarshal([]byte(memberBytes), &userInfo); err != nil {
		return "", "", err
	}

	return groupName, userInfo.UserEmail, nil
}
