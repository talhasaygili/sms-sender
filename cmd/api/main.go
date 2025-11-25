package main

import (
	"database/sql"
	"log"
	"net/http"
	"sms-sender/internal/storage/postgres"

	_ "github.com/lib/pq"
)

func main() {

	connStr := "user=smsuser password=smspassword dbname=smsdb sslmode=disable"
	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Fatalf("db connection error: %v\n", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("db ping error: %v\n", err)
	}

	_ = postgres.NewPostgresMessageRepository(db)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := "8081"

	log.Printf("Starting server on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Could not start server: %s", err)
	}
}
