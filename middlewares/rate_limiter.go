package middlewares

import (
	"encoding/json"
	"net/http"

	"golang.org/x/time/rate"
)

func RateLimit(next func(w http.ResponseWriter, r *http.Request)) http.Handler {
	limiter := rate.NewLimiter(1, 100)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limiter.Allow() {
			type Response struct {
				Message string `json:"message"`
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(Response{Message: "try again later"})
		} else {
			next(w, r)
		}
	})
}
