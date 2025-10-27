package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"letstalk/configs"
	"letstalk/entitys"
	"letstalk/services"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/jwt"
	"github.com/olebedev/emitter"
)

type UserController struct {
	s             *services.UserService
	mailService   *services.MailService
	EmailJobs     chan services.EmailJob
	friendService *services.FriendService
}

func NewUserController(s *services.UserService,
	mailService *services.MailService,
	friendService *services.FriendService) *UserController {
	return &UserController{s: s,
		mailService: mailService, friendService: friendService}
}

var SharedKey = []byte("sercrethatmaycontainch@r$32chars")

type TokenClaims struct {
	TokenClaims string `json:"tokenClaims"`
	UserID      int    `json:"userID"`
}

func (c *UserController) SignUpAddUser(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type Response struct {
		Message string `json:"message"`
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	e := &emitter.Emitter{}

	e.On("Signup", func(event *emitter.Event) {
		data := event.Args

		username := data[0].(string)
		email := data[1].(string)
		password := data[2].(string)

		hashPw, _ := services.HashPassword(password)
		uuid := uuid.New()
		meUuid := uuid.String()

		user := entitys.UsersLetstalk{
			Username:     username,
			Email:        email,
			Password:     hashPw,
			ReferralCode: meUuid,
		}
		c.s.SignUpAddUser(user)

		c.s.StoreCodeVerif(username, meUuid)

		c.EmailJobs <- services.EmailJob{
			To:      email,
			Subject: "Confirmation Verification",
			Body:    "Klik link untuk verifikasi: http://localhost:8081/verif/" + meUuid,
		}

		resp := Response{Message: "success create account, please check your email"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	e.Emit("Signup", req.Username, req.Email, req.Password)
}

func (c *UserController) SignUpWithReferral(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Username     string `json:"username"`
		Email        string `json:"email"`
		Password     string `json:"password"`
		ReferralCode string `json:"referralCode"`
	}

	type Response struct {
		Message string `json:"message"`
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// Inisialisasi emitter
	e := &emitter.Emitter{}

	// Event handler Signup
	e.On("Signup", func(event *emitter.Event) {
		data := event.Args

		username := data[0].(string)
		email := data[1].(string)
		password := data[2].(string)
		referralCode := data[3].(string)

		// Hash password dan simpan user
		hashPw, _ := services.HashPassword(password)
		uuid := uuid.New()
		meUuid := uuid.String()

		user := entitys.UsersLetstalk{
			Username:     username,
			Email:        email,
			Password:     hashPw,
			ReferralCode: meUuid,
		}
		c.s.SignUpAddUser(user)

		// Buat kode verifikasi

		c.s.StoreCodeVerif(username, meUuid)

		c.EmailJobs <- services.EmailJob{
			To:      email,
			Subject: "Confirmation Verification",
			Body:    "Klik link untuk verifikasi: http://localhost:8081/verif/" + meUuid,
		}

		userID := c.s.FindUserID(username)
		signUpWithReferral := c.friendService.SignUpWithReferral(userID, referralCode)
		resp := Response{Message: signUpWithReferral}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})	

	// Emit event Signup
	e.Emit("Signup", req.Username, req.Email, req.Password, req.ReferralCode)
}

func (c *UserController) GenerateToken(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	userID := c.s.FindUserID(req.Username)

	myClaims := TokenClaims{
		TokenClaims: req.Username,
		UserID:      userID,
	}

	token, err := jwt.Sign(jwt.HS256, SharedKey, myClaims, jwt.MaxAge(24*10*time.Hour))
	if err != nil {
		panic(err)
	}
	fmt.Print(token)
	user := entitys.UsersLetstalk{
		Username: req.Username,
		Password: req.Password,
	}

	login := c.s.SigninUser(user)
	if login == true {
		w.Header().Set("Authorization", "Bearer "+string(token))
		w.Header().Set("Content-Type", "application/json")
		fmt.Print(token)
		json.NewEncoder(w).Encode("success login")
	} else {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode("Failed to login")
	}
}
func (c *UserController) SigninUser(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Message string `json:"message"`
	}

	type Request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	user := entitys.UsersLetstalk{
		Username: req.Username,
		Password: req.Password,
	}

	userID := c.s.FindUserID(req.Username)

	fmt.Println("user id is", userID)
	myClaims := TokenClaims{
		TokenClaims: req.Username,
		UserID:      userID,
	}

	token, err := jwt.Sign(jwt.HS256, SharedKey, myClaims, jwt.MaxAge(24*10*time.Hour))
	if err != nil {
		panic(err)
	}

	fmt.Println(req.Username, userID)
	login := c.s.SigninUser(user)
	if login == true {
		w.Header().Set("Authorization", "Bearer "+string(token))
		w.Header().Set("Content-Type", "application/json")
		fmt.Print(token)
		json.NewEncoder(w).Encode("success login")
	} else {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode("Failed to login")
	}
}

func (c *UserController) Profile(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	authHeader := r.Header.Get("Authorization")
	partHeader := strings.Split(authHeader, "Bearer ")
	if len(partHeader) < 2 {
		http.Error(w, "invalid token", http.StatusUnauthorized)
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
	dataProfile := c.s.ProfileUser(username)

	rdb := configs.NewRedisClient()
	key := "profile:" + username

	res, err := rdb.Get(context.Background(), key).Result()
	if res == "" {
		value := fmt.Sprintf("%s,%s,%s",
			dataProfile.Username,
			dataProfile.Email,
		)

		op1 := rdb.Set(context.Background(), key, value, 10*24*time.Hour)
		if err := op1.Err(); err != nil {
			http.Error(w, "unable to cache data", http.StatusInternalServerError)
			return
		}

		res = value
	} else if err != nil {
		http.Error(w, "redis error", http.StatusInternalServerError)
		return
	}

	resp := Response{
		Username: dataProfile.Username,
		Email:    dataProfile.Email,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (c *UserController) Verification(w http.ResponseWriter, r *http.Request) {
	const prefix = "/verif/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.NotFound(w, r)
		return
	}

	pathVerif := strings.TrimPrefix(r.URL.Path, prefix)
	pathVerif = strings.TrimSuffix(pathVerif, "/")

	c.s.VerifyCode(pathVerif)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode("success to create account")
}
