package middlewares

import (
	"encoding/json"
	"letstalk/services"
	"net/http"
	"strings"

	"github.com/kataras/jwt"
)

type CreateGroupGuard struct {
	groupSvc *services.GroupService
}

func NewCreateGroup(groupSvc *services.GroupService) *CreateGroupGuard {
	return &CreateGroupGuard{groupSvc: groupSvc}
}
func (cgg *CreateGroupGuard) CreateGroupGuard(next func(w http.ResponseWriter, r *http.Request)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

		verifiedToken, err := jwt.Verify(jwt.HS256, sharedKey, []byte(jwtToken))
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
		guard := cgg.groupSvc.GuardCreateGroup(userID)

		if guard == false {
			w.WriteHeader(403)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(Response{Message: "your group already full"})
		} else {
			w.WriteHeader(200)
			next(w, r)
		}
	})
}
