package entitys

type RequestFriends struct {
	ID          int `gorm:"primaryKey"`
	RequesterID int
	FriendID    int
	Requester   *UsersLetstalk `gorm:"foreignKey:RequesterID;references:ID"`
	Friend      *UsersLetstalk `gorm:"foreignKey:FriendID;references:ID"`
}
