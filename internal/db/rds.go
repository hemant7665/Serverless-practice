package db

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/lib/pq"
)

var (
	DB   *sql.DB
	once sync.Once
)

func Init() (*sql.DB, error) {

	var err error

	once.Do(func() {

		cfg := LoadConfig()

		dsn := fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			cfg.Host,
			cfg.Port,
			cfg.User,
			cfg.Password,
			cfg.Name,
		)

		DB, err = sql.Open("postgres", dsn)

		if err != nil {
			return
		}

		err = DB.Ping()
	})

	return DB, err
}
