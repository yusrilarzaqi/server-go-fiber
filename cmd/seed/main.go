package main

import (
	"log"
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/database"
)

func main() {
	cfg := config.LoadConfig()

	log.Println("Seeding database ...")

	db, err := database.ConnectDatabase(cfg.DatabaseURL, cfg.MaxLifeTime)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.Seed(db); err != nil {
		log.Fatal(err)
	}
}
