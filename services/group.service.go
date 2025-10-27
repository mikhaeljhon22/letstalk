package services

import (
	"letstalk/ports"

	"github.com/lib/pq"
)

type GroupService struct {
	groupRepo ports.GroupRepository
}

func NewGroupService(groupRepo ports.GroupRepository) *GroupService {
	return &GroupService{groupRepo: groupRepo}
}

func (gs *GroupService) JoinGroup(groupName string, username string, userID int) bool {
	return gs.groupRepo.JoinGroup(groupName, username, userID)
}

func (gs *GroupService) JoinGroupWithUrl(groupID string, username string, userID int) bool {
	return gs.groupRepo.JoinGroupWithUrl(groupID, username, userID)
}

func (gs *GroupService) ExitGroup(username string, groupName string) bool {
	return gs.groupRepo.ExitGroup(username, groupName)
}

func (gs *GroupService) ChoseAdmin(groupName string, userID int, username string) string {
	return gs.groupRepo.ChoseAdmin(groupName, userID, username)
}

func (gs *GroupService) OnlyAdminCanChat(groupName string, onlyAdmin int) pq.Int64Array {
	return gs.groupRepo.OnlyAdminCanChat(groupName, onlyAdmin)
}

func (gs *GroupService) CheckAdminCanChatOrNo(groupName string) pq.Int64Array {
	return gs.groupRepo.CheckAdminCanChatOrNo(groupName)
}

func (gs *GroupService) GuardCreateGroup(ownerID int) bool {
	return gs.groupRepo.GuardCreateGroup(ownerID)
}
