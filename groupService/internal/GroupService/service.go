package GroupService

import (
	"errors"
	"github.com/jst-Frenzy/groupService/internal/kafka"
	"github.com/redis/go-redis/v9"
	"log"
)

const kafkaTopicNameForGroups = "groups"
const kafkaTopicNameForNotify = "notify"

type GroupService struct {
	postgresRepo  PostgresRepository
	kafkaProducer kafka.Producer
	redisRepo     RedisRepository
}

func NewGroupService(repo PostgresRepository, redisRepository RedisRepository, kafka kafka.Producer) *GroupService {
	return &GroupService{
		postgresRepo:  repo,
		redisRepo:     redisRepository,
		kafkaProducer: kafka,
	}
}

func (s *GroupService) CreateGroup(group Group, creatorID int) (int, error) {
	var creator = GroupMember{
		UserID: creatorID,
		Role:   "creator",
	}
	group.CreatorId = creatorID

	groupId, err := s.postgresRepo.CreateGroup(group, creator)

	if err != nil {
		return 0, err
	}

	user, err := s.getUserInfo(creatorID)

	if err != nil {
		log.Printf("Error to get user info: %v", err)
	}

	data := GroupRedis{
		ID:   groupId,
		Name: group.Name,
		Member: UserInfo{
			Id:    creatorID,
			Name:  user.Name,
			Email: user.Email,
		},
	}

	if err = s.redisRepo.CreateGroup(data); err != nil {
		log.Printf("Error to save group in redis: %v", err)
	}

	groupData := kafka.GroupCache{
		Id:   groupId,
		Name: group.Name,
	}

	if err = s.kafkaProducer.SendGroupCache(groupData, kafkaTopicNameForGroups); err != nil {
		log.Printf("Error to send kafka message: %v", err)
	}

	return groupId, nil
}

func (s *GroupService) AddUserToGroup(adderId, groupId, newUserId int) error {
	if err := s.postgresRepo.AddUserToGroup(adderId, groupId, newUserId); err != nil {
		return err
	}

	user, err := s.getUserInfo(newUserId)
	if err != nil {
		log.Printf("Error to get user info: %v", err)
	}

	redisData := UserInfo{
		Id:    newUserId,
		Name:  user.Name,
		Email: user.Email,
	}

	if err = s.redisRepo.AddMember(groupId, redisData); err != nil {
		log.Printf("Error to add member to group in redis: %v", err)
	}

	data := kafka.UserNotify{
		Event:   "add",
		UserID:  newUserId,
		GroupID: groupId,
	}

	if err = s.kafkaProducer.SendUserNotify(data, kafkaTopicNameForNotify); err != nil {
		log.Printf("error to send user notify")
	}

	return nil
}

func (s *GroupService) ChangeUserRole(changerID int, userData ChangeRole) (string, error) {
	if userData.Role != "admin" && userData.Role != "member" {
		return "", errors.New("invalid role")
	}

	newRole, err := s.postgresRepo.ChangeUserRole(changerID, userData.UserID, userData.GroupID, userData.Role)
	if err != nil {
		return "", err
	}

	data := kafka.UserNotify{
		Event:   "change",
		Role:    newRole,
		UserID:  userData.UserID,
		GroupID: userData.GroupID,
	}

	if err = s.kafkaProducer.SendUserNotify(data, kafkaTopicNameForNotify); err != nil {
		log.Printf("error to send user notify")
	}

	return newRole, nil
}

func (s *GroupService) DeleteUserFromGroup(deleterID, groupID, userID int) error {
	if err := s.postgresRepo.DeleteUserFromGroup(deleterID, groupID, userID); err != nil {
		return err
	}

	if err := s.redisRepo.DeleteMember(groupID, userID); err != nil {
		log.Printf("Error delete useer from redis: %v", err)
	}

	data := kafka.UserNotify{
		Event:   "delete",
		UserID:  userID,
		GroupID: groupID,
	}

	if err := s.kafkaProducer.SendUserNotify(data, kafkaTopicNameForNotify); err != nil {
		log.Printf("error to send user notify")
	}

	return nil
}

func (s *GroupService) HandleMessage(cache kafka.UserCache) error {
	return s.postgresRepo.AddUserCache(cache)
}

func (s *GroupService) getUserInfo(userID int) (UserInfo, error) {
	data, err := s.redisRepo.GetUserInfo(userID)
	if err == nil {
		return data, nil
	}

	if !errors.Is(err, redis.Nil) {
		log.Printf("Redis error: %v", err)
	}

	if data, err = s.postgresRepo.GetUserInfo(userID); err != nil {
		return UserInfo{}, err
	}

	go func() {
		if err = s.redisRepo.AddUserToCache(data); err != nil {
			log.Printf("Error to add user info to cache: %v", err)
		}
	}()

	return data, nil
}
