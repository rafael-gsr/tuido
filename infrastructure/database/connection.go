// Package database implements the database communication of the app
package database

import (
	"database/sql"
	"log"
)

func closeDB(db *sql.DB) {
	err := db.Close()
	if err != nil {
		log.Fatal("error on closing database connection ", err)
	}
}

func Connect() *sql.DB {
	db, err := sql.Open("sqlite", "")
	if err != nil {
		log.Fatal("db connect error: ", err)
	}
	defer closeDB(db)

	return db
}
