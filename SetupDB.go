package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var Db *sql.DB

func InitDB() {
	if _, err := os.Stat("books.db"); os.IsNotExist(err) {
		log.Println("Database file not found, creating a new one...")
		file, err := os.Create("books.db")
		if err != nil {
			log.Fatal(err)
		}
		file.Close()
	}

	var err error
	Db, err = sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err)
	}

	sqlStmt := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		firstname TEXT NOT NULL,
		lastname TEXT NOT NULL,
		email TEXT NOT NULL,
		mobile TEXT NULL,
		password TEXT
	);
	`
	_, err = Db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		return
	}
}
