package entitys

type Point struct {
	ID     int `gorm:"primaryKey"`
	UserID int
	User   *UsersLetstalk `gorm:"foreignKey:userID;references:ID"`
	Point  int
	Factor string
}
