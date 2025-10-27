package ports

import (
	"letstalk/entitys"

	"gorm.io/gorm"
)

type FriendRepositoryImpl struct {
	db *gorm.DB
}

func NewFriendRepository(db *gorm.DB) *FriendRepositoryImpl {
	return &FriendRepositoryImpl{}
}

type FriendRepository interface {
	RandomFriend(userID int) []entitys.UsersLetstalk
	ChatSave(chat string, userID int, channel string) bool
	ListChat(channel string) []string
	SendNotif(message string, sender string)
	CreateGroup(name string, userID int) bool
	ListGroup(userID int) []entitys.Groups
	GuardGroup(username string, groupName string) bool
	AddFriend(requesterID int, friendID int) string
	ListRequestedFriend(userID int) []entitys.UsersLetstalk
	AcceptRequestFriend(userID int, requesterID int) string
	CreateGroupWithDeadline(name string, deadline string, userID int) bool
	SignUpWithReferral(userID int, refferalCode string) string
}
