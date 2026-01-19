package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the SQLite database
func InitDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./habits.db")
	if err != nil {
		return nil, err
	}

	// Create tables
	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

// createTables creates the necessary database tables
func createTables(db *sql.DB) error {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	habitsTable := `
	CREATE TABLE IF NOT EXISTS habits (
		id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		start_date TEXT NOT NULL,
		done TEXT DEFAULT '[]',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`

	if _, err := db.Exec(usersTable); err != nil {
		return err
	}

	if _, err := db.Exec(habitsTable); err != nil {
		return err
	}

	return nil
}

// SeedData seeds the database with initial dummy data
func SeedData(db *sql.DB) error {
	// Check if user already exists
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return err
	}

	// If data already exists, skip seeding
	if count > 0 {
		log.Println("Database already seeded, skipping...")
		return nil
	}

	// Create dummy user
	_, err = db.Exec(`
		INSERT INTO users (email, name) 
		VALUES (?, ?)
	`, "dummy@example.com", "Dummy User")
	if err != nil {
		return err
	}

	// Create initial habits
	habits := []struct {
		id        string
		name      string
		startDate string
		done      string
	}{
		{
			id:        "1",
			name:      "Study",
			startDate: "2026-01-14",                                               // 5 days ago from 2026-01-19
			done:      `["2026-01-14", "2026-01-15", "2026-01-17", "2026-01-19"]`, // 3 days done, skip 2026-01-16, today done
		},
		{
			id:        "2",
			name:      "Clean the Bed",
			startDate: "2026-01-17",                   // 2 days ago from 2026-01-19
			done:      `["2026-01-17", "2026-01-19"]`, // done 2 days ago and today
		},
		{
			id:        "3",
			name:      "Water the Plants",
			startDate: "2026-01-19", // today
			done:      `[]`,         // undone
		},
	}

	for _, habit := range habits {
		_, err = db.Exec(`
			INSERT INTO habits (id, user_id, name, start_date, done)
			VALUES (?, 1, ?, ?, ?)
		`, habit.id, habit.name, habit.startDate, habit.done)
		if err != nil {
			return err
		}
	}

	log.Println("Database seeded successfully")
	return nil
}
