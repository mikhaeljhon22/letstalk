package ports

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type GroupRepositoryImpl struct {
	db *gorm.DB
}

func NewGroupRepository(db *gorm.DB) *GroupRepositoryImpl {
	return &GroupRepositoryImpl{}
}

type GroupRepository interface {
	JoinGroup(groupName string, username string, userID int) bool
	JoinGroupWithUrl(groupID string, username string, userID int) bool
	ExitGroup(username string, groupName string) bool
	ChoseAdmin(groupName string, userID int, username string) string
	OnlyAdminCanChat(groupName string, onlyAdmin int) pq.Int64Array
	CheckAdminCanChatOrNo(groupName string) pq.Int64Array
	GuardCreateGroup(ownerID int) bool
}
