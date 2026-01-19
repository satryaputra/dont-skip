package main

import (
	"database/sql"
	"encoding/json"
)

// GetAllHabits retrieves all habits for a user
func GetAllHabits(db *sql.DB, userID int) ([]Habit, error) {
	rows, err := db.Query(`
		SELECT id, user_id, name, start_date, done, created_at 
		FROM habits 
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var habits []Habit
	for rows.Next() {
		var habitDB HabitDB
		if err := rows.Scan(
			&habitDB.ID,
			&habitDB.UserID,
			&habitDB.Name,
			&habitDB.StartDate,
			&habitDB.Done,
			&habitDB.CreatedAt,
		); err != nil {
			return nil, err
		}

		habit, err := habitDB.ToHabit()
		if err != nil {
			return nil, err
		}
		habits = append(habits, *habit)
	}

	if habits == nil {
		habits = []Habit{}
	}

	return habits, nil
}

// GetHabitByID retrieves a single habit by ID
func GetHabitByID(db *sql.DB, id string, userID int) (*Habit, error) {
	var habitDB HabitDB
	err := db.QueryRow(`
		SELECT id, user_id, name, start_date, done, created_at 
		FROM habits 
		WHERE id = ? AND user_id = ?
	`, id, userID).Scan(
		&habitDB.ID,
		&habitDB.UserID,
		&habitDB.Name,
		&habitDB.StartDate,
		&habitDB.Done,
		&habitDB.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return habitDB.ToHabit()
}

// CreateHabitDB creates a new habit in the database
func CreateHabitDB(db *sql.DB, habit *Habit) error {
	habitDB, err := FromHabit(habit)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO habits (id, user_id, name, start_date, done)
		VALUES (?, ?, ?, ?, ?)
	`, habitDB.ID, habitDB.UserID, habitDB.Name, habitDB.StartDate, habitDB.Done)

	return err
}

// UpdateHabitDB updates an existing habit
func UpdateHabitDB(db *sql.DB, habit *Habit) error {
	habitDB, err := FromHabit(habit)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		UPDATE habits 
		SET name = ?, start_date = ?, done = ?
		WHERE id = ? AND user_id = ?
	`, habitDB.Name, habitDB.StartDate, habitDB.Done, habitDB.ID, habitDB.UserID)

	return err
}

// DeleteHabitDB deletes a habit
func DeleteHabitDB(db *sql.DB, id string, userID int) error {
	_, err := db.Exec(`
		DELETE FROM habits 
		WHERE id = ? AND user_id = ?
	`, id, userID)

	return err
}

// ToggleHabitDateDB toggles a date in the habit's done array
func ToggleHabitDateDB(db *sql.DB, habitID string, userID int, date string) (*Habit, error) {
	// Get current habit
	habit, err := GetHabitByID(db, habitID, userID)
	if err != nil {
		return nil, err
	}

	// Toggle the date
	found := false
	var newDone []string
	for _, d := range habit.Done {
		if d == date {
			found = true
			continue // Skip this date (remove it)
		}
		newDone = append(newDone, d)
	}

	// If date wasn't found, add it
	if !found {
		newDone = append(habit.Done, date)
	}

	// Ensure empty array instead of nil
	if newDone == nil {
		newDone = []string{}
	}

	habit.Done = newDone

	// Convert to JSON
	doneJSON, err := json.Marshal(habit.Done)
	if err != nil {
		return nil, err
	}

	// Update the database
	_, err = db.Exec(`
		UPDATE habits 
		SET done = ?
		WHERE id = ? AND user_id = ?
	`, string(doneJSON), habitID, userID)
	if err != nil {
		return nil, err
	}

	return habit, nil
}
