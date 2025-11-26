package main

import (
	"database/sql"
	"log"
	"net/http"
	"sms-sender/internal/api"
	dbpkg "sms-sender/internal/db"
	"sms-sender/internal/service"
	"sms-sender/internal/storage/postgres"
	"time"

	_ "github.com/lib/pq"
)

func main() {

	// DB connection
	connStr := "user=smsuser password=smspassword dbname=smsdb sslmode=disable"
	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Fatalf("db connection error: %v\n", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("db ping error: %v\n", err)
	}

	// Run migrations
	if err := dbpkg.RunMigrations(db); err != nil {
		log.Fatalf("could not run migrations: %v\n", err)
	}

	// Repository
	messageRepo := postgres.NewPostgresMessageRepository(db)

	// Services
	webhookURL := "https://webhook.site/9684af7e-a5f7-4890-8681-ce5df9a687a5"
	authKey := "auth-key"

	messageSender := service.NewMessageSender(messageRepo, webhookURL, authKey)
	messageService := service.NewMessageService(messageRepo)

	// Scheduler
	scheduler := service.NewScheduler(messageSender, 2*time.Minute)

	// Handler
	handler := api.NewHandler(scheduler, messageService)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := "8081"

	log.Printf("Starting server on port %s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Could not start server: %s", err)
	}
}
