package entitys

import "github.com/lib/pq"

type FriendLists struct {
	ID       int           `gorm:"primaryKey"`
	UserID   int           `gorm:"uniqueIndex"`
	FriendID pq.Int64Array `gorm:"type:integer[]"`
}
