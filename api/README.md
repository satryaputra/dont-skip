# Habit Tracker API

A RESTful API built with Go and SQLite for tracking daily habits.

## Features

- CRUD operations for habits
- Toggle completion dates for habits
- SQLite database for persistence
- CORS enabled for frontend integration
- Dummy user authentication

## Setup

1. Install dependencies:
```bash
cd api
go mod download
```

2. Run the server:
```bash
go run .
```

The API will start on `http://localhost:8080`

## API Endpoints

### Get all habits
```
GET /api/habits
```

### Create a new habit
```
POST /api/habits
Content-Type: application/json

{
  "name": "Exercise",
  "startDate": "2026-01-19"  // optional, defaults to today
}
```

### Update a habit
```
PUT /api/habits/{id}
Content-Type: application/json

{
  "name": "Updated name",  // optional
  "startDate": "2026-01-20",  // optional
  "done": ["2026-01-19", "2026-01-20"]  // optional
}
```

### Delete a habit
```
DELETE /api/habits/{id}
```

### Toggle a date for a habit
```
POST /api/habits/{id}/toggle
Content-Type: application/json

{
  "date": "2026-01-19"
}
```

## Database Schema

### Users Table
- id (INTEGER PRIMARY KEY)
- email (TEXT)
- name (TEXT)
- created_at (DATETIME)

### Habits Table
- id (TEXT PRIMARY KEY)
- user_id (INTEGER)
- name (TEXT)
- start_date (TEXT)
- done (TEXT - JSON array of dates)
- created_at (DATETIME)

## Default Data

The API comes with a dummy user (ID: 1) and three sample habits:
1. Study
2. Clean the Bed
3. Water the Plants
