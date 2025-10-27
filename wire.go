// wire.go
//go:build wireinject
// +build wireinject

package main

import (
	"letstalk/controllers"
	"letstalk/databaseService"
	"letstalk/services"

	"github.com/google/wire"
	"gorm.io/gorm"
)

func InitializeWire(db *gorm.DB) (*controllers.UserController, *controllers.FriendController, error) {
	wire.Build(
		databaseService.NewDatabaseService,
		services.NewFriendService,
		services.NewGroupService,
		services.NewMailService,
		services.NewNotifService,
		services.NewUserService,
		controllers.NewUserController,
		controllers.NewFriendController,
	)
	return nil, nil, nil
}
