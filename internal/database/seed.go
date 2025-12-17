package database

import (
	"errors"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	var admin User

	if err := db.Where("email = ?", "admin@gmail.com").First(&admin).Error; err != nil {
		log.Println("Seed user already exists skiping...")
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// skiping
			return nil
		}
		return nil
	}

	admin = User{
		Username: "Admin",
		Email:    "admin@gmail.com",
		Password: "password",
		Role:     "admin",
	}

	if err := db.Create(&admin).Error; err != nil {
		log.Fatal("Failed to seed user", err)
		return err
	}

	log.Println("Seed user success created")

	books := []Book{
		{
			ID:     uuid.New(),
			Title:  "Clean Code",
			Author: "Robert C. Martin",
			Image:  "",
			Status: "available",
		},
		{
			ID:     uuid.New(),
			Title:  "Desgin Patterns",
			Author: "Gang of Four",
			Image:  "",
			Status: "available",
		},
	}

	for _, book := range books {
		var existing Book
		if err := db.Where("title = ?", book.Title).First(&existing).Error; err == nil {
			continue
		}
		if err := db.Create(&book).Error; err != nil {
			log.Fatal("Failed to seed book", err)
			return err
		}
	}

	log.Println("Seed book success created")

	return nil
}
