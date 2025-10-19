package entitys

type JoinnedGroups struct {
	ID        int `gorm:"primaryKey"`
	GroupName string
	GroupID   string
	Username  string
	UserID    int           `gorm:"not null;index"`
	User      UsersLetstalk `gorm:"foreignKey:UserID;references:ID"`
}
