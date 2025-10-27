package databaseService

import (
	"context"
	"fmt"
	"letstalk/entitys"
	"letstalk/services"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type DatabaseService struct {
	db        *gorm.DB
	cassandra *CassandraService
	s         *services.UserService
}

func NewDatabaseService(db *gorm.DB, s *services.UserService) *DatabaseService {
	return &DatabaseService{db: db, s: s}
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

	findGroup := db.db.Where("group_id = ?", groupID).First(&groups)
	findUsername := db.db.Where("username = ?", username).First(&joinedGroup)
	if findUsername.RowsAffected > 0 {
		return false
	} else {
		fmt.Print(findGroup.RowsAffected)
		if findGroup.RowsAffected > 0 {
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

func (db *DatabaseService) AddFriend(requesterID int, friendID int) string {
	var requestFriend entitys.RequestFriends
	var friendList entitys.FriendLists

	findRequester := db.db.Where("requester_id = ?", requesterID).First(&requestFriend)
	if findRequester.RowsAffected > 0 {
		return "you already send request friend"
	} else {
		db.db.Where("user_id = ?", requesterID).First(&friendList)

		for _, user := range friendList.FriendID {
			var checkFriend entitys.FriendLists

			check := db.db.Where("user_id = ?", user).First(&checkFriend)

			if check.RowsAffected > 0 {
				return "Already make relation friend"
			}
		}
		requestFriend := &entitys.RequestFriends{
			RequesterID: requesterID,
			FriendID:    friendID,
		}
		fmt.Print(requesterID, friendID)
		db.db.Create(&requestFriend)
		return "success send request friend"
	}
}

func (db *DatabaseService) ListRequestedFriend(userID int) []entitys.UsersLetstalk {
	var requestFriends []entitys.RequestFriends
	var users []entitys.UsersLetstalk

	if err := db.db.Where("friend_id = ?", userID).Find(&requestFriends).Error; err != nil {
		return []entitys.UsersLetstalk{}
	}

	for _, req := range requestFriends {
		var user entitys.UsersLetstalk
		if err := db.db.Where("id = ?", req.RequesterID).First(&user).Error; err == nil {
			users = append(users, user)
		}
	}

	return users
}
func (db *DatabaseService) AcceptRequestFriend(userID int, requesterID int) string {
	var request entitys.RequestFriends
	var friendListUser entitys.FriendLists
	var friendListRequester entitys.FriendLists

	db.db.Where("requester_id = ? AND friend_id = ?", requesterID, userID).Delete(&request)

	resUser := db.db.Where("user_id = ?", userID).First(&friendListUser)
	if resUser.RowsAffected == 0 {

		friendListUser.UserID = userID
	}

	resRequester := db.db.Where("user_id = ?", requesterID).First(&friendListRequester)
	if resRequester.RowsAffected == 0 {
		friendListRequester.UserID = requesterID
	}

	if !contains(friendListUser.FriendID, int64(requesterID)) {
		friendListUser.FriendID = append(friendListUser.FriendID, int64(requesterID))
	}
	if !contains(friendListRequester.FriendID, int64(userID)) {
		friendListRequester.FriendID = append(friendListRequester.FriendID, int64(userID))
	}

	db.db.Save(&friendListUser)
	db.db.Save(&friendListRequester)

	return "Done"
}

func contains(arr []int64, val int64) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}

func (db *DatabaseService) CreateGroupWithDeadline(name string, deadline string, userID int) bool {
	var deadlineTime time.Time
	var groups entitys.Groups
	switch deadline {
	case "30s":
		deadlineTime = time.Now().Add(30 * time.Second)
	case "1m":
		deadlineTime = time.Now().Add(1 * time.Minute)
	case "5m":
		deadlineTime = time.Now().Add(5 * time.Minute)
	case "10m":
		deadlineTime = time.Now().Add(10 * time.Minute)
	case "1h":
		deadlineTime = time.Now().Add(1 * time.Hour)
	default:
		return false
	}
	ctx, cancel := context.WithDeadline(context.Background(), deadlineTime)

	done := make(chan bool, 1)
	go func() {
		<-done
		//action service
		uuid, _ := uuid.NewUUID()
		create := entitys.Groups{
			GroupName: name + ":temporary",
			GroupID:   uuid,
			OwnerID:   userID,
		}
		db.db.Create(&create)
		fmt.Print("group created")
		<-ctx.Done()
	}()

	done <- true
	<-ctx.Done()
	cancel()

	//action service two
	db.db.Where("group_name = ?", name+":temporary").Delete(&groups)
	fmt.Print("group deleted")
	return true
}

func (db *DatabaseService) GuardCreateGroup(ownerID int) bool {
	var count int64
	var point entitys.Point
	db.db.Raw(`SELECT COUNT(*) FROM GROUPS WHERE owner_id = ?`, ownerID).Scan(&count)

	db.db.Where("user_id = ?", ownerID).First(&point)

	if point.Point == 150 {
		db.db.Raw(`SELECT COUNT(*) FROM GROUPS WHERE owner_id = ?`, ownerID).Scan(&count)
		if count >= 15 {
			return false
		} else {
			return true
		}
	} else {
		if count >= 10 {
			return false
		} else {
			return true
		}
	}
}

func (db *DatabaseService) SignUpWithReferral(userID int, referralCode string) string {
	pointAdd := &entitys.Point{
		UserID: userID,
		Point:  100,
		Factor: "referral:" + referralCode,
	}

	db.db.Create(&pointAdd)
	return "sucess create account with refferal code by " + referralCode
}
