package main

import (
	"database/sql"
	"encoding/json"
	"time"
)

// User represents a user in the system
type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Habit represents a habit to track
type Habit struct {
	ID        string   `json:"id"`
	UserID    int      `json:"user_id"`
	Name      string   `json:"name"`
	StartDate string   `json:"startDate"`
	Done      []string `json:"done"`
	CreatedAt string   `json:"created_at"`
}

// HabitDB represents a habit in the database with JSON done dates
type HabitDB struct {
	ID        string
	UserID    int
	Name      string
	StartDate string
	Done      string // JSON array of dates
	CreatedAt string
}

// ToHabit converts HabitDB to Habit
func (h *HabitDB) ToHabit() (*Habit, error) {
	var done []string
	if h.Done != "" && h.Done != "null" {
		if err := json.Unmarshal([]byte(h.Done), &done); err != nil {
			return nil, err
		}
	}
	if done == nil {
		done = []string{}
	}

	return &Habit{
		ID:        h.ID,
		UserID:    h.UserID,
		Name:      h.Name,
		StartDate: h.StartDate,
		Done:      done,
		CreatedAt: h.CreatedAt,
	}, nil
}

// FromHabit converts Habit to HabitDB
func FromHabit(h *Habit) (*HabitDB, error) {
	doneJSON, err := json.Marshal(h.Done)
	if err != nil {
		return nil, err
	}

	return &HabitDB{
		ID:        h.ID,
		UserID:    h.UserID,
		Name:      h.Name,
		StartDate: h.StartDate,
		Done:      string(doneJSON),
		CreatedAt: h.CreatedAt,
	}, nil
}

// CreateHabitRequest represents a request to create a new habit
type CreateHabitRequest struct {
	Name      string `json:"name"`
	StartDate string `json:"startDate,omitempty"`
}

// UpdateHabitRequest represents a request to update a habit
type UpdateHabitRequest struct {
	Name      string   `json:"name,omitempty"`
	StartDate string   `json:"startDate,omitempty"`
	Done      []string `json:"done,omitempty"`
}

// ToggleDateRequest represents a request to toggle a date for a habit
type ToggleDateRequest struct {
	Date string `json:"date"`
}

// NullString is a helper to handle NULL values in database
func NullString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}
