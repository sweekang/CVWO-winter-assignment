package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/config"
	"github.com/CVWO/sample-go-app/internal/database"
	"github.com/CVWO/sample-go-app/internal/router"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// timeout after 5s
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	client, err := database.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return fmt.Errorf("database startup: %w", err)
	}
	defer client.Close()

	issuer, err := auth.NewTokenIssuer(client, cfg.AccessTokenSecret)
	if err != nil {
		return fmt.Errorf("token startup: %w", err)
	}

	// seed before accepting requests
	seedCtx, cancelSeed := context.WithTimeout(context.Background(), 5*time.Second)
	service := auth.NewService(client)
	err = service.SeedSuperadmin(seedCtx, cfg.SuperadminUsername, cfg.SuperadminPassword)
	cancelSeed()
	if err != nil {
		return fmt.Errorf("seed superadmin: %w", err)
	}

	r, err := router.Setup(client, issuer, cfg.FrontendOrigin, cfg.CookieSecure)
	if err != nil {
		return fmt.Errorf("router startup: %w", err)
	}
	log.Println("Database connection verified")
	log.Println("Listening on port 8000 at http://localhost:8000!")

	return http.ListenAndServe(":8000", r)
}
