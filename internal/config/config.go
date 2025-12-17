package config

import (
	"log"
	"os"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL      string
	JWTAccessSecret  string
	JWTRefreshSecret string
	Port             string
	AllowOrigin      string

	// Token Expiry time
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration

	// Security
	BcryptCost int

	// Database
	MaxLifeTime time.Duration

	// App
	APIVersion   string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

func LoadConfig() *Config {
	cfg := &Config{
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		JWTAccessSecret:  os.Getenv("JWT_ACCESS_SECRET"),
		JWTRefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),
		Port:             os.Getenv("PORT"),
		// Default values
		APIVersion:         APIVersion,
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour, // 7 Days
		BcryptCost:         10,                 // Standart cost
		MaxLifeTime:        5 * time.Minute,
		ReadTimeout:        5 * time.Second,
		WriteTimeout:       10 * time.Second,
		IdleTimeout:        120 * time.Second,
		AllowOrigin:        "http://localhost:3000",
	}

	if cfg.DatabaseURL == "" {
		if isTestEnv() {
			log.Println("[WARN] DATABASE_URL not set, skiping fatal in test mode")
		} else {
			log.Fatal("FATAL: DATABASE_URL environtment variable not set")
		}
	}

	if cfg.JWTAccessSecret == "" && cfg.JWTRefreshSecret == "" {
		if isTestEnv() {
			log.Println("[WARN] JWT_SECRET not set, skiping fatal in test mode")
		} else {
			log.Fatal("FATAL: JWT_SECRET environtment variable not set")
		}
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	return cfg
}

const (
	APIVersion = "/api/v1"
)

func isTestEnv() bool {
	return strings.HasSuffix(os.Args[0], ".test")
}
