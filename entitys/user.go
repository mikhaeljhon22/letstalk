package entitys

import (
	"time"
)

type UsersLetstalk struct {
	ID           int    `gorm:"primaryKey"`
	Username     string `gorm:"size:100"`
	Email        string `gorm:"size:100;unique"`
	Password     string
	Code         string
	IsActive     bool `gorm:"default:false"`
	GroupID      int
	Group        *Groups `gorm:"foreignKey:GroupID;references:GroupID"`
	CreatedAt    time.Time
	ReferralCode string
}
