package services

import (
	"letstalk/entitys"
	"letstalk/ports"
)

type FriendService struct {
	friendRepo ports.FriendRepository
}

func NewFriendService(friendRepo ports.FriendRepository) *FriendService {
	return &FriendService{friendRepo: friendRepo}
}

func (friendService *FriendService) RandomFriend(userID int) []entitys.UsersLetstalk {
	return friendService.friendRepo.RandomFriend(userID)
}

func (friendService *FriendService) ChatSave(chat string, userID int, channel string) bool {
	return friendService.friendRepo.ChatSave(chat, userID, channel)
}

func (friendService *FriendService) ListChat(channel string) []string {
	return friendService.friendRepo.ListChat(channel)
}

func (friendService *FriendService) CreateGroup(name string, userID int) bool {
	return friendService.friendRepo.CreateGroup(name, userID)
}

func (friendService *FriendService) ListGroup(userID int) []entitys.Groups {
	return friendService.friendRepo.ListGroup(userID)
}

func (friendService *FriendService) GuardGroup(username string, groupName string) bool {
	return friendService.friendRepo.GuardGroup(username, groupName)
}
