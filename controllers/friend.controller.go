package controllers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"letstalk/entitys"
	"letstalk/services"
	"net/http"
	"strings"
	"time"

	"letstalk/databaseService"

	"github.com/kataras/jwt"
	"github.com/lib/pq"
)

type FriendController struct {
	friendService *services.FriendService
	kafkaService  *services.KafkaService
	cassandra     *databaseService.CassandraService
	groupService  *services.GroupService
	s             *services.UserService
}

func NewFriendController(friendService *services.FriendService,
	groupService *services.GroupService, s *services.UserService) *FriendController {
	return &FriendController{friendService: friendService,
		groupService: groupService, s: s}
}

func (fc *FriendController) RandomFriend(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Data []entitys.UsersLetstalk `json:"data"`
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID
	randomFriend := fc.friendService.RandomFriend(userID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Data: randomFriend})
}

func (fc *FriendController) ChatRedirect(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}

	username := claims.TokenClaims

	http.Redirect(w, r, "/chat/"+username, http.StatusSeeOther)
}

func ChatHandler(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimPrefix(r.URL.Path, "/chat/")

	tmpl, err := template.ParseFiles("./html/test.html")
	if err != nil {
		http.Error(w, "cannot load template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, map[string]string{
		"Username": username,
	})
}
func (fc *FriendController) ListChat(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		SelfChat   []string `json:"data"`
		FriendChat []string `json:"friendChat"`
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	username := claims.TokenClaims
	fmt.Println("username is " + username)

	path := r.URL.Path
	segments := strings.Split(path, "/chat/")
	lastSegment := ""
	if len(segments) > 1 {
		lastSegment = strings.Split(strings.Trim(segments[1], "/"), "?")[0]
	}

	if lastSegment == "" {
		http.Error(w, "missing friend segment in path", http.StatusBadRequest)
		fmt.Println("Missing friend segment in URL")
		return
	}
	channel := lastSegment + ":" + username
	friendChannel := username + ":" + lastSegment
	cassandra := databaseService.NewCassandraService()
	selfChat := cassandra.ListChat(channel)
	friendChat := cassandra.ListChat(friendChannel)

	resp := Response{
		SelfChat:   selfChat,
		FriendChat: friendChat,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (fc *FriendController) Notifications(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		return
	}

	type Response struct {
		Message string `json:"message"`
	}

	notifMsg := fc.kafkaService.ConsumService("notifications", 10*time.Second, "")

	w.Header().Set("Content-Type", "application/json")

	fmt.Println("[Notif API] Dapat notif:", notifMsg)

	resp := Response{Message: notifMsg}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (fc *FriendController) ListNotif(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message []string `json:"message"`
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}

	listNotif := fc.cassandra.ListNotif(claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	resp := Response{Message: listNotif}
	json.NewEncoder(w).Encode(resp)
}

func (fc *FriendController) CreateGroup(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Name string `json:"name"`
	}

	type Response struct {
		Message bool `json:"message"`
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID
	createGroup := fc.friendService.CreateGroup(req.Name, userID)

	w.Header().Set("Content-Type", "applicaation/json")
	json.NewEncoder(w).Encode(Response{Message: createGroup})
}

func (fc *FriendController) ListGroup(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		List []entitys.Groups `json:"list"`
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID
	listGroup := fc.friendService.ListGroup(userID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{List: listGroup})
}

func (fc *FriendController) ListChatGroup(w http.ResponseWriter, r *http.Request) {
	type ChatItem struct {
		Username string    `json:"username"`
		Time     time.Time `json:"time"`
		Message  string    `json:"message"`
	}

	type Response struct {
		Group   string     `json:"group"`
		Message []ChatItem `json:"message"`
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/list/chatGroup/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	listChatGroup := fc.cassandra.ListChatGroup(path) // []map[string]interface{}

	var chatItems []ChatItem
	for _, item := range listChatGroup {
		chatItem := ChatItem{}

		if v, ok := item["username"].(string); ok {
			chatItem.Username = v
		}
		if v, ok := item["time"].(time.Time); ok {
			chatItem.Time = v
		}
		if v, ok := item["message"].(string); ok {
			chatItem.Message = v
		}

		chatItems = append(chatItems, chatItem)
	}

	response := Response{
		Group:   path,
		Message: chatItems,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (fc *FriendController) JoinGroup(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message bool `json:"message"`
	}

	type Request struct {
		GroupName string `json:"groupName"`
		Username  string `json:"username"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID

	joinGroup := fc.groupService.JoinGroup(req.GroupName, req.Username, userID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: joinGroup})

}

func (fc *FriendController) GuardGroup(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message bool `json:"message"`
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/guard/group/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	username := claims.TokenClaims
	guardGroup := fc.friendService.GuardGroup(username, path)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: guardGroup})
}

func (fc *FriendController) JoinGroupWithUrl(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message bool `json:"message"`
	}
	path := strings.TrimPrefix(r.URL.Path, "/join/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	username := claims.TokenClaims
	userID := claims.UserID
	fmt.Print("path " + path)
	joinGroup := fc.groupService.JoinGroupWithUrl(path, username, userID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: joinGroup})
}

func (fc *FriendController) ExitGroup(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message bool `json:"message"`
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/exit/group/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	username := claims.TokenClaims
	exitGroup := fc.groupService.ExitGroup(username, path)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: exitGroup})

}

func (fc *FriendController) ChoseAdmin(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message string `json:"message"`
	}
	type Request struct {
		Username string `json:"username"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/chose/admin/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	userID := fc.s.FindUserID(req.Username)
	choseAdmin := fc.groupService.ChoseAdmin(path, userID, req.Username)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: choseAdmin})
}

func (fc *FriendController) OnlyAdminCanChat(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		OnlyAdmin int `json:"onlyAdmin"`
	}
	type Response struct {
		AdminID pq.Int64Array `json:"adminID"`
		Message string        `json:"message"`
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/setting/onlyAdmin/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	if req.OnlyAdmin == 1 {
		fc.groupService.OnlyAdminCanChat(path, 1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Response{Message: "success setting only admin can chat"})
	} else {
		fc.groupService.OnlyAdminCanChat(path, 0)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Response{Message: "all"})
	}

}

func (fc *FriendController) CheckAdminCanChatOrNo(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		AdminID pq.Int64Array `json:"adminID"`
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/check/onlyAdmin/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	adminID := fc.groupService.CheckAdminCanChatOrNo(path)
	fmt.Print(adminID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{AdminID: adminID})
}

func (fc *FriendController) AddFriend(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	type Response struct {
		Message string `json:"message"`
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/add/friend/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	friendID := fc.s.FindUserID(path)
	userID := claims.UserID
	addFriend := fc.friendService.AddFriend(userID, friendID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: addFriend})
}

func (fc *FriendController) ListRequestedFriend(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	type Response struct {
		Message []string `json:"message"`
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/profile/user/")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	userID := claims.UserID
	listRequestedFriends := fc.friendService.ListRequestedFriend(userID)

	for _, users := range listRequestedFriends {
		var user []string
		user = append(user, users.Username)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Response{Message: user})
	}
}

func (fc *FriendController) AcceptRequestFriend(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	type Response struct {
		Message string `json:"message"`
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "")
	if path == "" {
		http.Error(w, "Missing chat group identifier", http.StatusBadRequest)
		return
	}

	requesterID := fc.s.FindUserID(path)
	userID := claims.UserID
	acc := fc.friendService.AcceptRequestFriend(userID, requesterID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: acc})
}

func (fc *FriendController) CreateGroupWithDeadline(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "missing Authorization header", http.StatusUnauthorized)
		return
	}

	type Response struct {
		Message string `json:"message"`
	}

	type Request struct {
		Name     string `json:"name"`
		Deadline string `json:"deadline"`
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(400)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	partHeader := strings.SplitN(authHeader, "Bearer ", 2)
	if len(partHeader) < 2 || strings.TrimSpace(partHeader[1]) == "" {
		http.Error(w, "invalid token format", http.StatusUnauthorized)
		return
	}

	jwtToken := partHeader[1]

	verifiedToken, err := jwt.Verify(jwt.HS256, SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims TokenClaims
	err = verifiedToken.Claims(&claims)
	if err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(200)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: "success created group " + req.Name})

	userID := claims.UserID
	fc.friendService.CreateGroupWithDeadline(req.Name, req.Deadline, userID)

}

/*
{
    "Username": "togelbos",
    "Password": "Akuanakkaya123"
}
*/
