package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/CVWO/sample-go-app/internal/database"
	"github.com/CVWO/sample-go-app/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// load env variables
	err := godotenv.Load()
	if err != nil {
		return fmt.Errorf("load .env: %w", err)
	}

	// attempt db connection
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("No database url supplied")
	}

	// timeout after 5s
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	client, err := database.Open(ctx, databaseURL)
	cancel()
	if err != nil {
		return fmt.Errorf("database startup: %w", err)
	}
	defer client.Close()

	log.Println("Database connection verified")
	r := router.Setup(client)
	log.Println("Listening on port 8000 at http://localhost:8000!")

	return http.ListenAndServe(":8000", r)
}
