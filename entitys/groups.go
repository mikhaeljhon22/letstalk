package entitys

import (
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type Groups struct {
	ID        int `gorm:"primaryKey"`
	GroupName string
	GroupID   uuid.UUID `gorm:"type:uuid;not null;unique"`
	DescGroup string
	OwnerID   int
	AdminID   pq.Int64Array `gorm:"type:integer[]"`
	OnlyAdmin int
	Owner     *UsersLetstalk `gorm:"foreignKey:OwnerID;references:ID"`
}
