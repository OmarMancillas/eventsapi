package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

type Event struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateEventRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var db *sql.DB

func init() {
	var err error

	db, err = sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	if err := createSchema(); err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	log.Println("database initialized")
}

func createSchema() error {
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		return err
	}

	_, err = db.Exec(string(schema))
	return err
}

func main() {
	defer db.Close()

	http.HandleFunc("/events", handleEvents)
	http.HandleFunc("/events/", handleEventByID)

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// handleEvents handles GET /events and POST /events
func handleEvents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		createEvent(w, r)
	case http.MethodGet:
		listEvents(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "method not allowed"})
	}
}

// handleEventByID handles GET /events/{id}
func handleEventByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "method not allowed"})
		return
	}

	id := r.URL.Path[len("/events/"):]
	if id == "" {
		handleEvents(w, r)
		return
	}

	_, err := uuid.Parse(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid event ID format"})
		return
	}

	getEventByID(w, r, id)
}

// createEvent handles POST /events
func createEvent(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var req CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request payload"})
		return
	}

	if req.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "title cannot be empty"})
		return
	}

	if len(req.Title) > 100 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "title cannot exceed 100 characters"})
		return
	}

	if req.StartTime.After(req.EndTime) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "start time must be before end time"})
		return
	}

	id := uuid.New()
	event := Event{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		CreatedAt:   time.Now().UTC(),
	}

	query := `
        INSERT INTO events (id, title, description, start_time, end_time, created_at)
        VALUES (?, ?, ?, ?, ?, ?)
    `
	_, err := db.ExecContext(ctx, query, id.String(), event.Title, event.Description, event.StartTime, event.EndTime, event.CreatedAt)
	if err != nil {
		log.Printf("Error inserting event: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to create event"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}

// listEvents handles GET /events
func listEvents(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	query := `
        SELECT id, title, description, start_time, end_time, created_at
        FROM events
        ORDER BY start_time ASC
    `

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		log.Printf("Error querying events: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to retrieve events"})
		return
	}
	defer rows.Close()

	events := make([]Event, 0)
	for rows.Next() {
		var event Event
		var id string
		if err := rows.Scan(&id, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt); err != nil {
			log.Printf("Error scanning event: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to parse events"})
			return
		}
		event.ID, _ = uuid.Parse(id)
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Error iterating events: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to retrieve events"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// getEventByID handles GET /events/{id}
func getEventByID(w http.ResponseWriter, r *http.Request, id string) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	query := `
        SELECT id, title, description, start_time, end_time, created_at
        FROM events
        WHERE id = ?
    `

	var event Event
	var dbid string
	err := db.QueryRowContext(ctx, query, id).Scan(&dbid, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "event not found"})
			return
		}
		log.Printf("Error querying event: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to retrieve event"})
		return
	}

	event.ID, _ = uuid.Parse(dbid)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}
