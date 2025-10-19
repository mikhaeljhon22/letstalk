package main

import (
	"letstalk/ports"
	"letstalk/services"

	"github.com/google/wire"
)

func InitializerHandler() {
	wire.Build(
		ports.NewGroupRepository,
		ports.NewFriendRepository,
		services.NewFriendService,
		services.NewGroupService,
		services.NewMailService,
		services.NewNotifService,
		services.NewUserService,
	)
}
