package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	AccessTokenSecret  string
	FrontendOrigin     string
	CookieSecure       bool
	SuperadminUsername string
	SuperadminPassword string
}

// load .env
func Load() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("load .env: %w", err)
		}
		err = godotenv.Load("../.env")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("load ../.env: %w", err)
		}
	}
	return fromEnvironment()
}

func fromEnvironment() (Config, error) {
	cfg := Config{
		DatabaseURL:        strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AccessTokenSecret:  strings.TrimSpace(os.Getenv("ACCESS_TOKEN_SECRET")),
		FrontendOrigin:     strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN")),
		SuperadminUsername: strings.TrimSpace(os.Getenv("SUPERADMIN_USERNAME")),
		SuperadminPassword: os.Getenv("SUPERADMIN_PASSWORD"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.AccessTokenSecret == "" {
		return Config{}, fmt.Errorf("ACCESS_TOKEN_SECRET is required")
	}
	if cfg.SuperadminUsername == "" && cfg.SuperadminPassword == "" {
		cfg.SuperadminUsername = "superadmin"
		cfg.SuperadminPassword = "admin123"
	} else if cfg.SuperadminUsername == "" || cfg.SuperadminPassword == "" {
		return Config{}, fmt.Errorf("SUPERADMIN_USERNAME and SUPERADMIN_PASSWORD must both be set or both be empty")
	}
	if cfg.FrontendOrigin == "" {
		cfg.FrontendOrigin = "http://localhost:5173"
	}

	origin, err := url.Parse(cfg.FrontendOrigin)
	if err != nil {
		return Config{}, fmt.Errorf("FRONTEND_ORIGIN must be a valid HTTP or HTTPS origin")
	}
	validScheme := origin.Scheme == "http" || origin.Scheme == "https"
	extraParts := origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != ""
	if !validScheme || origin.Hostname() == "" || extraParts || strings.Contains(cfg.FrontendOrigin, "*") {
		return Config{}, fmt.Errorf("FRONTEND_ORIGIN must contain only scheme, host, and optional port")
	}
	if origin.Scheme == "http" {
		address := net.ParseIP(origin.Hostname())
		loopback := strings.EqualFold(origin.Hostname(), "localhost") || (address != nil && address.IsLoopback())
		if !loopback {
			return Config{}, fmt.Errorf("FRONTEND_ORIGIN must use HTTPS outside localhost")
		}
	}
	cfg.CookieSecure = origin.Scheme == "https"
	return cfg, nil
}
