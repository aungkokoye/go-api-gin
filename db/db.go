package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error

	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic("Could not connect to Database!")
	}

	DB.SetMaxOpenConns(10)
	DB.SetConnMaxIdleTime(3)

	createUserTable()
	createEventTable()
	createResisterTable()
}

func createEventTable() {
	createEventTable := `CREATE TABLE IF NOT EXISTS events(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		date_time DATETIME NOT NULL,
		user_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id)
	)`

	_, err := DB.Exec(createEventTable)

	if err != nil {
		panic("Could not create events table!")
	}
}

func createUserTable() {
	createUserTable := `CREATE TABLE IF NOT EXISTS users(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	)`

	_, err := DB.Exec(createUserTable)

	if err != nil {
		panic("Could not create users table!")
	}
}

func createResisterTable() {
	createRegisterTable := `CREATE TABLE IF NOT EXISTS registers(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		event_id INTEGER,
		UNIQUE(user_id, event_id),
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (event_id) REFERENCES events(id)
	)`

	_, err := DB.Exec(createRegisterTable)

	if err != nil {
		panic("Could not create registers table!")
	}
}