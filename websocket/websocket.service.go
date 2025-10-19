package websocket

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"letstalk/controllers"

	"letstalk/databaseService"

	"letstalk/services"

	"github.com/gorilla/websocket"
	"github.com/kataras/jwt"
)

type Client struct {
	conn    *websocket.Conn
	channel string
}

type Messagee struct {
	Channel string   `json:"channel"`
	Message []string `json:"message"`
	From    string   `json:"from"`
}

var (
	channels = make(map[string][]*Client)
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

func join(channel string, c *Client) {
	for _, cl := range channels[channel] {
		if c == cl {
			return
		}
	}
	c.channel = channel
	channels[channel] = append(channels[channel], c)
}

func broadcast(channel string, data []byte) {
	clients := channels[channel]

	for i := 0; i < len(clients); i++ {
		if err := clients[i].conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Fatal(err)
			clients = append(clients[:i], clients[i+1])
			i--
		}
	}
}

func HandleWS(w http.ResponseWriter, r *http.Request) {
	cassandraService := databaseService.NewCassandraService()
	jwtToken := r.URL.Query().Get("token")

	channel := r.URL.Query().Get("channel")
	if channel == "" {
		channel = "general"
	}

	verifiedToken, err := jwt.Verify(jwt.HS256, controllers.SharedKey, []byte(jwtToken))
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	var claims controllers.TokenClaims
	if err := verifiedToken.Claims(&claims); err != nil {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	client := &Client{conn: conn}
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var m Messagee
		if err := json.Unmarshal(msg, &m); err != nil {
			log.Println("⚠️ invalid JSON:", err)
			continue
		}

		join(m.Channel, client)

		// --- Pastikan m.Message punya isi ---
		if len(m.Message) < 2 {
			log.Println("⚠️ invalid message format:", m.Message)
			continue
		}

		m.From = m.Message[0]
		log.Println("pesan", m.Message[0], m.Message[1])

		// --- Simpan ke database ---
		cassandraService.ChatSave(m.Message[1], claims.UserID, m.From, claims.TokenClaims)

		userID := strconv.Itoa(claims.UserID)
		services.EmitService("notifications", []byte(userID+":"+m.Message[1]))

		encryptedBytes, err := services.Encrypt([]byte(m.Message[1]))
		if err != nil {
			log.Println("encrypt error:", err)
			continue
		}

		encryptedStr := base64.StdEncoding.EncodeToString(encryptedBytes)
		cassandraService.NotifSave(claims.UserID, encryptedStr, m.From)

		data, _ := json.Marshal(m)
		broadcast(m.Channel, data)
	}

	for ch, cl := range channels {
		for i, c := range cl {
			if c == client {
				channels[ch] = append(cl[:i], cl[i+1])
				break
			}
		}
	}
}
