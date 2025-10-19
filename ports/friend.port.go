package ports

import (
	"letstalk/entitys"
)

type FriendRepositoryImpl struct{}

func NewFriendRepository() {
	return
}

type FriendRepository interface {
	RandomFriend(userID int) []entitys.UsersLetstalk
	ChatSave(chat string, userID int, channel string) bool
	ListChat(channel string) []string
	SendNotif(message string, sender string)
	CreateGroup(name string, userID int) bool
	ListGroup(userID int) []entitys.Groups
	GuardGroup(username string, groupName string) bool
}
