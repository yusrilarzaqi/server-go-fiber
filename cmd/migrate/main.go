package main

import (
	"log"
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/database"
)

func main() {
	cfg := config.LoadConfig()

	db, err := database.ConnectDatabase(cfg.DatabaseURL, cfg.MaxLifeTime)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return
	}
	if err := database.RunMigration(db); err != nil {
		log.Fatalf("Failed to run migration: %v", err)
	}
}
