package GroupService

import (
	"errors"
	"github.com/jst-Frenzy/groupService/internal/kafka"
	"gorm.io/gorm"
)

type PostgresRepository interface {
	AddUserCache(cache kafka.UserCache) error
	CreateGroup(Group, GroupMember) (int, error)
	AddUserToGroup(adderId, groupId, newUserId int) error
	ChangeUserRole(changerID, userID, groupID int, newRole string) (string, error)
	DeleteUserFromGroup(deleterID, groupId, userID int) error
	GetUserInfo(userID int) (UserInfo, error)
	GetGroupName(groupID int) (string, error)
}

type postgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *postgresRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateGroup(group Group, creator GroupMember) (int, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&group).Error; err != nil {
			return err
		}

		creator.GroupID = group.Id

		if err := tx.Create(&creator).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	return creator.GroupID, nil
}

func (r *postgresRepository) AddUserCache(cache kafka.UserCache) error {
	if err := r.db.Table("users_cache").Create(&cache).Error; err != nil {
		return err
	}
	return nil
}

func (r *postgresRepository) AddUserToGroup(adderId, groupId, newUserId int) error {
	if adderId == newUserId {
		return errors.New("invalid user")
	}

	var adminCheck struct {
		IsAdmin  bool `gorm:"column:is_admin"`
		IsExists bool `gorm:"column:is_exists"`
	}

	if err := r.db.Raw(`
	SELECT 
		EXISTS (
			SELECT 1 
			FROM group_members gm1
			WHERE gm1.group_id = ? 
			  AND gm1.user_id = ? 
			  AND (gm1.role = 'admin' OR gm1.role = 'creator')
		) AS is_admin,
		EXISTS (
			SELECT 1 
			FROM group_members gm2 
			WHERE gm2.group_id = ? AND gm2.user_id = ?
		) AS is_exists
	`, groupId, adderId, groupId, newUserId).Scan(&adminCheck).Error; err != nil {
		return err
	}

	if !adminCheck.IsAdmin {
		return errors.New("you don't have enough rights to add a user")
	}

	if adminCheck.IsExists {
		return errors.New("user already in group")
	}

	var newGroupMember = GroupMember{
		GroupID: groupId,
		UserID:  newUserId,
		Role:    "member",
	}

	if err := r.db.Table("group_members").Create(&newGroupMember).Error; err != nil {
		return err
	}

	return nil
}

func (r *postgresRepository) DeleteUserFromGroup(deleterID, groupID, userID int) error {
	if deleterID == userID {
		return errors.New("you can't delete yourself")
	}
	res := r.db.Exec(`
	DELETE FROM group_members
	WHERE group_id = ? AND user_id = ?
	AND EXISTS(
	    SELECT 1
	    FROM group_members deleter
	    WHERE
	        deleter.group_id = ? AND deleter.user_id = ?
	    	AND(
	    	    (deleter.role = 'creator' AND deleter.user_id != ?)
	    		OR
	    	    (deleter.role = 'admin' AND (
	    	        SELECT role FROM group_members
	    	        WHERE user_id = ? AND group_id = ?
	    	    ) = 'member')
	    	)
	)
	`, groupID, userID, groupID, deleterID, userID, userID, groupID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("you don't have enough rights to delete a user")
	}
	return nil
}

func (r *postgresRepository) ChangeUserRole(changerID, userID, groupID int, newRole string) (string, error) {
	if changerID == userID {
		return "", errors.New("you can't change your role")
	}
	var changedRole string
	res := r.db.Raw(`
	UPDATE group_members target
	SET role = ?
	FROM group_members changer
	LEFT JOIN groups g ON g.id = changer.group_id
	WHERE
	    target.group_id = ? AND target.user_id = ?
		AND changer.group_id = ? AND changer.user_id = ?
		AND (
			(changer.role = 'admin' AND target.role = 'member')
			OR
	    	(changer.user_id = g.creator_id)
		)
	RETURNING target.role
	`, newRole, groupID, userID, groupID, changerID).Scan(&changedRole)

	if res.Error != nil {
		return "", res.Error
	}

	if res.RowsAffected == 0 {
		return "", errors.New("you don't have enough rights to change a user role")
	}
	return changedRole, nil
}

func (r *postgresRepository) GetUserInfo(userID int) (UserInfo, error) {
	var userInfo UserInfo
	if err := r.db.Table("users_cache").
		Select("user_id, username, user_email").
		Where("user_id = ?", userID).
		First(&userInfo).Error; err != nil {
		return userInfo, err
	}

	return userInfo, nil
}

func (r *postgresRepository) GetGroupName(groupID int) (string, error) {
	var result struct {
		Name string `json:"name"`
	}
	if err := r.db.Table("groups").Where("id = ?", groupID).First(&result).Error; err != nil {
		return "", err
	}
	return result.Name, nil
}
