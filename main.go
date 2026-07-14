package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// godotenv.Load is optional — in Docker/production, env vars are
	// injected directly and there is no .env file, so we just log and
	// continue rather than treating a missing file as fatal.
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file found, relying on real environment variables")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET env var is required")
	}

	db, err := connectDB()
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}
	log.Println("connected to database")

	app := &App{db: db}

	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/health", app.health).Methods(http.MethodGet)
	r.HandleFunc("/auth/register", app.register).Methods(http.MethodPost)
	r.HandleFunc("/auth/login", app.login).Methods(http.MethodPost)

	// Protected routes — require Authorization: Bearer <token>
	r.HandleFunc("/tickets", authenticate(app.createTicket)).Methods(http.MethodPost)
	r.HandleFunc("/tickets", authenticate(app.listTickets)).Methods(http.MethodGet)
	r.HandleFunc("/tickets/{id}", authenticate(app.getTicketByID)).Methods(http.MethodGet)
	r.HandleFunc("/tickets/{id}/status", authenticate(app.updateTicketStatus)).Methods(http.MethodPatch)

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
