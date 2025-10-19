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
	"path/filepath"

	"github.com/joho/godotenv"
)

type Notification struct {
	Message string `json:"message"`
	Time    string `json:"time"`
}

func main() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	configs.NewRedisClient()
	database := configs.ConnectPostgre()
	database.AutoMigrate(&entitys.UsersLetstalk{}, &entitys.Groups{},
		&entitys.JoinnedGroups{})
	log.Println("success connect")

	service := services.NewUserService(database)
	mailService := services.NewMailService()

	controller := controllers.NewUserController(service, mailService)

	friendRepo := databaseService.NewDatabaseService(database)
	groupRepo := databaseService.NewDatabaseService(database)
	friendService := services.NewFriendService(friendRepo)

	groupService := services.NewGroupService(groupRepo)
	friendController := controllers.NewFriendController(friendService, groupService, service)
	rateLimitRoutes := map[string]http.HandlerFunc{
		"/api/signup":             controller.SignUpAddUser,
		"/api/signin":             controller.SigninUser,
		"/verif/":                 controller.Verification,        // verifikasi email dari link
		"/ws":                     websocket.HandleWS,             // websocket untuk komunikasi real-time
		"/api/realtime/notif":     friendController.Notifications, // notifikasi streaming
		"/api/list/chatGroup/":    friendController.ListChatGroup,
		"/api/setting/onlyAdmin/": friendController.OnlyAdminCanChat,
		"/api/check/onlyAdmin/":   friendController.CheckAdminCanChatOrNo,
	}
	routes := map[string]http.HandlerFunc{
		"/api/profile":       controller.Profile,
		"/api/random/friend": friendController.RandomFriend,
		"/api/list/chat/":    friendController.ListChat,
		"/api/list/notif":    friendController.ListNotif,
		"/api/create/group":  friendController.CreateGroup,
		"/api/list/group":    friendController.ListGroup,
		"/api/join/group":    friendController.JoinGroup,
		"/api/guard/group/":  friendController.GuardGroup,
		"/join/":             friendController.JoinGroupWithUrl,
		"/api/exit/group/":   friendController.ExitGroup,
		"/api/chose/admin/":  friendController.ChoseAdmin,
	}

	for path, handler := range routes {
		rateLimiter := middlewares.RateLimit(middlewares.JWTVerif(handler))
		http.Handle(path, rateLimiter)
	}

	for path, handler := range rateLimitRoutes {
		rateLimiter := middlewares.RateLimit(handler)
		http.Handle(path, rateLimiter)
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

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
