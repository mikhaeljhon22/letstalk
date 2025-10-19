package databaseService

import (
	"fmt"
	"letstalk/entitys"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type DatabaseService struct {
	db        *gorm.DB
	cassandra *CassandraService
}

func NewDatabaseService(db *gorm.DB) *DatabaseService {
	return &DatabaseService{db: db}
}

func (db *DatabaseService) RandomFriend(userID int) []entitys.UsersLetstalk {
	var results []entitys.UsersLetstalk
	db.db.Raw(`SELECT username FROM users_letstalks WHERE id <> ? ORDER BY RANDOM() DESC`, userID).Scan(&results)
	return results
}

func (db *DatabaseService) ChatSave(chat string, userID int, channel string) bool {
	return true
}

func (db *DatabaseService) ListChat(username string) []string {
	// Contoh implementasi
	return []string{"Hello " + username}
}

func (db *DatabaseService) SendNotif(message string, sender string) {

}

func (db *DatabaseService) CreateGroup(name string, userID int) bool {
	uuid, _ := uuid.NewUUID()
	groupData := &entitys.Groups{
		GroupName: name,
		GroupID:   uuid,
		OwnerID:   userID,
	}

	var groups entitys.Groups
	findGroup := db.db.Where("group_name = ?", name).First(&groups)

	if findGroup.RowsAffected > 0 {
		return false
	} else {
		db.db.Create(groupData)
		return true
	}
}

func (db *DatabaseService) ListGroup(userID int) []entitys.Groups {
	var groups []entitys.Groups
	db.db.Where("user_id = ? ", userID).Find(&groups)
	return groups
}

func (db *DatabaseService) JoinGroup(groupName string, username string, userID int) bool {
	if db == nil || db.db == nil {
		fmt.Println("Database not initialized")
		return false
	}

	if groupName == "" || username == "" || userID == 0 {
		fmt.Println("Invalid input")
		return false
	}

	var user entitys.UsersLetstalk
	if err := db.db.Where("username = ?", username).First(&user).Error; err != nil {
		return false
	}

	var joinedGroup entitys.JoinnedGroups
	if err := db.db.Where("username = ? AND group_name = ?", username, groupName).First(&joinedGroup).Error; err == nil {
		return false
	}

	joinnedGroup := &entitys.JoinnedGroups{
		GroupName: groupName,
		Username:  username,
		UserID:    userID,
	}
	if err := db.db.Create(joinnedGroup).Error; err != nil {
		fmt.Println("Failed to join group:", err)
		return false
	}

	return true
}

func (db *DatabaseService) GuardGroup(username string, groupName string) bool {
	var groups entitys.JoinnedGroups
	find := db.db.Where("username = ? AND group_name = ? ", username, groupName).First(&groups)

	if find.RowsAffected > 0 {
		return true
	} else {
		return false
	}
}

func (db *DatabaseService) JoinGroupWithUrl(groupID string, username string, userID int) bool {
	var groups entitys.Groups
	var joinedGroup entitys.JoinnedGroups

	fmt.Print("adalah " + groupID)
	findGroup := db.db.Where("group_id = ?", groupID).First(&groups)
	findUsername := db.db.Where("username = ?", username).First(&joinedGroup)
	if findUsername.RowsAffected > 0 {
		return false
	} else {
		fmt.Print(findGroup.RowsAffected)
		if findGroup.RowsAffected > 0 {
			fmt.Print("itu")
			groupsJoin := entitys.JoinnedGroups{
				GroupName: groups.GroupName,
				Username:  username,
				UserID:    userID,
			}
			result := db.db.Create(&groupsJoin)
			if result.Error != nil {
				fmt.Println("Error saat insert:", result.Error)
			} else {
				fmt.Println("Rows affected:", result.RowsAffected)
				fmt.Println("Inserted ID:", groupsJoin.ID)
			}
			return true
		}
		return false
	}
}

func (db *DatabaseService) ExitGroup(username string, groupName string) bool {
	var joinnedGroup entitys.JoinnedGroups

	findUsername := db.db.Where("username = ?", username).First(&joinnedGroup)
	if findUsername.RowsAffected > 0 {
		db.db.Where("username =  ?", username).Delete(&joinnedGroup)
		return true
	}
	return false
}

func (db *DatabaseService) ChoseAdmin(groupName string, userID int, username string) string {
	var joinnedGroup entitys.JoinnedGroups
	var groups entitys.Groups

	findUsername := db.db.Where("username = ? AND group_name = ?", username, groupName).First(&joinnedGroup)
	if findUsername.RowsAffected == 0 {
		return "user not found"
	}

	db.db.Where("group_name = ?", groupName).First(&groups)

	for _, adminID := range groups.AdminID {
		if adminID == int64(userID) {
			return "Already exists admin"
		}
	}
	if groups.AdminID == nil {
		groups.AdminID = pq.Int64Array{}
	}

	groups.AdminID = append(groups.AdminID, int64(userID))

	if err := db.db.Save(&groups).Error; err != nil {
		fmt.Println("Gagal update AdminID:", err)
		return "Failed update admin"
	}

	return "success add " + username + " to admin"
}

func (db *DatabaseService) OnlyAdminCanChat(groupName string, onlyAdmin int) pq.Int64Array {
	var groups entitys.Groups

	db.db.Model(&groups).Where("group_name = ?", groupName).Update("only_admin", onlyAdmin)
	db.db.Where("group_name").First(&groups)
	return groups.AdminID
}

func (db *DatabaseService) CheckAdminCanChatOrNo(groupName string) pq.Int64Array {
	var groups entitys.Groups

	db.db.Where("group_name = ? ", groupName).First(&groups)
	if groups.OnlyAdmin > 0 {
		db.db.Where("group_name = ?", groupName).First(&groups)
		return groups.AdminID
	} else {
		return pq.Int64Array{}
	}
}
