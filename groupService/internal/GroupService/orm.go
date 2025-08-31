package GroupService

import "time"

type Group struct {
	Id        int    `json:"id"`
	Name      string `json:"name" validate:"required"`
	CreatorId int    `json:"creatorId"`
}

type GroupMember struct {
	GroupID  int       `json:"group_id" validate:"required"`
	UserID   int       `json:"user_id" validate:"required"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type ChangeRole struct {
	UserID  int    `json:"user_id" validate:"required"`
	GroupID int    `json:"group_id" validate:"required"`
	Role    string `json:"role" validate:"required"`
}

type UserInfo struct {
	Id    int    `gorm:"column:user_id" json:"user_id"`
	Name  string `gorm:"column:username" json:"username"`
	Email string `gorm:"column:user_email" json:"user_email"`
}

type GroupRedis struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Member UserInfo `json:"member"`
}
