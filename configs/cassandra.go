package configs

import (
	"log"

	"github.com/gocql/gocql"
)

func ConnectCassandra() *gocql.Session {
	cluster := gocql.NewCluster("127.0.0.1")
	cluster.Keyspace = "letstalk"
	cluster.Consistency = gocql.Quorum

	session, err := cluster.CreateSession()
	if err != nil {
		log.Fatalf("Error creating Cassandra session: %v", err)
	}
	return session
}
