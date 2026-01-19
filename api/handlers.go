package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

const DUMMY_USER_ID = 1

// GetHabits returns all habits for the dummy user
func GetHabits(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		habits, err := GetAllHabits(db, DUMMY_USER_ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(habits)
	}
}

// CreateHabit creates a new habit
func CreateHabit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateHabitRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if req.Name == "" {
			http.Error(w, "name is required", http.StatusBadRequest)
			return
		}

		// Use current date if startDate not provided
		startDate := req.StartDate
		if startDate == "" {
			startDate = time.Now().Format("2006-01-02")
		}

		habit := &Habit{
			ID:        strconv.FormatInt(time.Now().UnixNano(), 10),
			UserID:    DUMMY_USER_ID,
			Name:      req.Name,
			StartDate: startDate,
			Done:      []string{},
			CreatedAt: time.Now().Format(time.RFC3339),
		}

		if err := CreateHabitDB(db, habit); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(habit)
	}
}

// UpdateHabit updates an existing habit
func UpdateHabit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		var req UpdateHabitRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Get existing habit
		habit, err := GetHabitByID(db, id, DUMMY_USER_ID)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "habit not found", http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Update fields if provided
		if req.Name != "" {
			habit.Name = req.Name
		}
		if req.StartDate != "" {
			habit.StartDate = req.StartDate
		}
		if req.Done != nil {
			habit.Done = req.Done
		}

		if err := UpdateHabitDB(db, habit); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(habit)
	}
}

// DeleteHabit deletes a habit
func DeleteHabit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		if err := DeleteHabitDB(db, id, DUMMY_USER_ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// ToggleHabitDate toggles a date in the habit's done array
func ToggleHabitDate(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		var req ToggleDateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if req.Date == "" {
			http.Error(w, "date is required", http.StatusBadRequest)
			return
		}

		habit, err := ToggleHabitDateDB(db, id, DUMMY_USER_ID, req.Date)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "habit not found", http.StatusNotFound)
				return
			}
			http.Error(w, fmt.Sprintf("error toggling date: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(habit)
	}
}
