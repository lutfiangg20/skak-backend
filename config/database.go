package config

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

var (
	Db  *sqlx.DB
	err error
)

func InitDB() *sqlx.DB {
	Db, err = sqlx.Open("sqlite3", "./skak.db")
	if err != nil {
		log.Fatal(err)
	}

	migrate(Db)

	return Db
}

func migrate(db *sqlx.DB) {
	fmt.Println("migrate")
	schema := `
	CREATE TABLE IF NOT EXISTS players (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		play INTEGER default 0,
		win INTEGER default 0,
		draw INTEGER default 0,
		lose INTEGER default 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	db.MustExec(schema)
}
