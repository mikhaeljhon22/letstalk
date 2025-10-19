package databaseService

import (
	"encoding/base64"
	"letstalk/configs"
	"letstalk/services"
	"log"
	"time"

	"github.com/gocql/gocql"
)

type CassandraService struct {
}

func NewCassandraService() *CassandraService {
	return &CassandraService{}
}

var (
	cs = configs.ConnectCassandra()
)

func (casandra *CassandraService) ChatSave(chat string, userID int, channel string, username string) bool {
	log.Println(channel)
	encryptedBytes, err := services.Encrypt([]byte(chat))
	if err != nil {
		log.Println("Encrypt error:", err)
		return false
	}

	encryptedStr := base64.StdEncoding.EncodeToString(encryptedBytes)

	if chat == "" {
		return true
	} else {
		err = cs.Query(`
    INSERT INTO letstalk.chat (user_id, time, chat, channel, username) 
    VALUES (?, toTimestamp(now()), ?, ?, ?)`,
			userID, encryptedStr, channel, username).Consistency(gocql.One).Exec()

		if err != nil {
			log.Println("Insert error:", err)
			return false
		}

		log.Println("Insert successful")
		return true
	}
}
func (cassandra *CassandraService) ListChat(channel string) []string {
	var chats []string

	iter := cs.Query(
		`SELECT chat FROM letstalk.chat WHERE channel = ? ALLOW FILTERING`, channel,
	).Consistency(gocql.One).Iter()

	var encChat string
	for iter.Scan(&encChat) {
		encBytes, err := base64.StdEncoding.DecodeString(encChat)
		if err != nil {
			log.Println("Error decoding Base64:", err)
			continue
		}

		decBytes, err := services.Decrypt(encBytes)
		if err != nil {
			log.Println("Error decrypting message:", err)
			continue
		}

		chats = append(chats, string(decBytes))
	}

	if err := iter.Close(); err != nil {
		log.Println("Error closing iterator:", err)
	}
	log.Println(chats)

	return chats
}

func (cassandra *CassandraService) NotifSave(userID int, message string, sender string) {
	notifID := gocql.TimeUUID()

	err := cs.Query(
		`INSERT INTO letstalk.notifications (user_id, notif_id, message, sender, time)
         VALUES (?, ?, ?, ?, toTimestamp(now()))`,
		userID, notifID, message, sender,
	).Consistency(gocql.One).Exec()

	if err != nil {
		log.Println("Error inserting notif:", err)
		return
	}
}

func (cassandra *CassandraService) ListNotif(userID int) []string {
	var notif []string

	iter := cs.Query(
		`SELECT message FROM letstalk.notifications WHERE user_id = ? ALLOW FILTERING`, userID).Consistency(gocql.One).Iter()

	var encChat string
	for iter.Scan(&encChat) {
		encBytes, err := base64.StdEncoding.DecodeString(encChat)
		if err != nil {
			log.Println("Error decoding Base64:", err)
			continue
		}

		decBytes, err := services.Decrypt(encBytes)
		if err != nil {
			log.Println("Error decrypting message:", err)
			continue
		}

		notif = append(notif, string(decBytes))
	}

	if err := iter.Close(); err != nil {
		log.Println("Error closing iterator:", err)
	}
	log.Println(notif)

	return notif
}

func (cassandra *CassandraService) ListChatGroup(channel string) []map[string]interface{} {
	var chats []map[string]interface{}

	iter := cs.Query(
		`SELECT username, time, chat FROM letstalk.chat WHERE channel = ? ALLOW FILTERING`, channel,
	).Consistency(gocql.One).Iter()

	var username string
	var timeVal time.Time
	var encChat string

	for iter.Scan(&username, &timeVal, &encChat) {
		// Decode dari Base64
		encBytes, err := base64.StdEncoding.DecodeString(encChat)
		if err != nil {
			log.Println("Error decoding Base64:", err)
			continue
		}

		// Dekripsi isi chat
		decBytes, err := services.Decrypt(encBytes)
		if err != nil {
			log.Println("Error decrypting message:", err)
			continue
		}

		// Tambahkan ke slice hasil
		chats = append(chats, map[string]interface{}{
			"username": username,
			"time":     timeVal,
			"message":  string(decBytes),
		})
	}

	if err := iter.Close(); err != nil {
		log.Println("Error closing iterator:", err)
	}

	log.Println("Decrypted chat group:", chats)
	return chats
}
