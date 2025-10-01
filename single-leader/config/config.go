package config

import (
	"log"

	"github.com/jmoiron/sqlx"
)

type DBs struct {
	Leader *sqlx.DB
	Follower *sqlx.DB
}

func InitDB(leaderDSN, followerDSN string) *DBs {
	leader, err := sqlx.Connect("postgres", leaderDSN)
	if err != nil {
		log.Fatalf("failed to connect leader: %v", err)
	}

	follower, err := sqlx.Connect("postgres", followerDSN)
	if err != nil {
		log.Fatalf("failed to connect follower: %v", err)
	}

	return &DBs{
		Leader: leader,
		Follower: follower,
	}
}