package main

import (
	"letstalk/configs"
	"letstalk/controllers"
	"letstalk/databaseService"
	"letstalk/entitys"
	"letstalk/middlewares"
	"letstalk/services"
	"letstalk/websocket"

	"log"
	"net/http"
	_ "net/http/pprof"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Notification struct {
	Message string `json:"message"`
	Time    string `json:"time"`
}

func main() {
	// Load .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	configs.NewRedisClient()
	database := configs.ConnectPostgre()
	database.AutoMigrate(&entitys.UsersLetstalk{}, &entitys.Groups{}, &entitys.JoinnedGroups{},
		&entitys.FriendLists{}, &entitys.RequestFriends{},
		&entitys.Point{})
	log.Println("success connect database")

	// Initialize via wire-generated (or hand-written) injector.
	// Note: run the program with `go run .` so all package files are compiled together.

	service := services.NewUserService(database)
	mailService := services.NewMailService()

	friendRepo := databaseService.NewDatabaseService(database, service)
	groupRepo := databaseService.NewDatabaseService(database, service)
	friendService := services.NewFriendService(friendRepo)

	controller := controllers.NewUserController(service, mailService, friendService)

	groupService := services.NewGroupService(groupRepo)
	friendController := controllers.NewFriendController(friendService, groupService, service)
	mailService = services.NewMailService()
	emailJobs := services.StartEmailWorkerPool(mailService, 5)
	controller.EmailJobs = emailJobs

	http.HandleFunc("/api/signup", controller.SignUpAddUser)
	http.HandleFunc("/api/signin", controller.SigninUser)
	http.HandleFunc("/verif/", controller.Verification)
	http.HandleFunc("/ws", websocket.HandleWS)
	http.HandleFunc("/api/realtime/notif", friendController.Notifications)
	http.HandleFunc("/api/list/chatGroup/", friendController.ListChatGroup)
	http.HandleFunc("/api/setting/onlyAdmin/", friendController.OnlyAdminCanChat)
	http.HandleFunc("/api/check/onlyAdmin/", friendController.CheckAdminCanChatOrNo)
	http.HandleFunc("/api/signup/withRefferal", controller.SignUpWithReferral)
		
	createGroupGuard := middlewares.NewCreateGroup(groupService)

	routes := map[string]http.HandlerFunc{
		"/api/profile":                controller.Profile,
		"/api/random/friend":          friendController.RandomFriend,
		"/api/list/chat/":             friendController.ListChat,
		"/api/list/notif":             friendController.ListNotif,
		"/api/create/group":           http.HandlerFunc(createGroupGuard.CreateGroupGuard(http.HandlerFunc(friendController.CreateGroup)).ServeHTTP),
		"/api/list/group":             friendController.ListGroup,
		"/api/join/group":             friendController.JoinGroup,
		"/api/guard/group/":           friendController.GuardGroup,
		"/join/":                      friendController.JoinGroupWithUrl,
		"/api/exit/group/":            friendController.ExitGroup,
		"/api/chose/admin/":           friendController.ChoseAdmin,
		"/api/add/friend/":            friendController.AddFriend,
		"/api/list/requestFriend/":    friendController.ListRequestedFriend,
		"/api/accept/":                friendController.AcceptRequestFriend,
		"/api/create/group/temporary": http.HandlerFunc(createGroupGuard.CreateGroupGuard(http.HandlerFunc(friendController.CreateGroupWithDeadline)).ServeHTTP),
	}

	for path, handler := range routes {
		jwt := middlewares.JWTVerif(handler)
		http.Handle(path, jwt)
	}

	http.HandleFunc("/chat/", func(w http.ResponseWriter, r *http.Request) {
		filePath := filepath.Join("html", "chat.html")
		http.ServeFile(w, r, filePath)
	})

	http.HandleFunc("/listfriend", func(w http.ResponseWriter, r *http.Request) {
		filePath := filepath.Join("html", "listfriend.html")
		http.ServeFile(w, r, filePath)
	})

	http.HandleFunc("/notif", func(w http.ResponseWriter, r *http.Request) {
		filePath := filepath.Join("html", "notif.html")
		http.ServeFile(w, r, filePath)
	})

	http.HandleFunc("/group/chat/", func(w http.ResponseWriter, r *http.Request) {
		filePath := filepath.Join("html", "group.html")
		http.ServeFile(w, r, filePath)
	})

	fs := http.FileServer(http.Dir("./html"))
	http.Handle("/html/", http.StripPrefix("/html/", fs))

	log.Println("Server started on :8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
