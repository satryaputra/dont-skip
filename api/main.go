package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	// Initialize database
	db, err := InitDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Seed initial data
	if err := SeedData(db); err != nil {
		log.Fatal("Failed to seed data:", err)
	}

	// Create router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Habit routes
	api.HandleFunc("/habits", GetHabits(db)).Methods("GET")
	api.HandleFunc("/habits", CreateHabit(db)).Methods("POST")
	api.HandleFunc("/habits/{id}", UpdateHabit(db)).Methods("PUT")
	api.HandleFunc("/habits/{id}", DeleteHabit(db)).Methods("DELETE")
	api.HandleFunc("/habits/{id}/toggle", ToggleHabitDate(db)).Methods("POST")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
