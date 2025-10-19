package services

import "letstalk/ports"

type NotifService struct {
	repo ports.FriendRepository
}

func NewNotifService(repo ports.FriendRepository) *NotifService {
	return &NotifService{repo: repo}
}

func (notif *NotifService) SendNotif(message string, sender string) {
	notif.repo.SendNotif(message, sender)
}
