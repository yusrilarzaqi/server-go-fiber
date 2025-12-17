package database

import (
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDatabase(dsn string, maxLifetime time.Duration) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlaying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(maxLifetime)

	return db, nil
}

func RunMigration(db *gorm.DB) error {
	log.Println("Running migration database...")
	if err := db.AutoMigrate(
		&User{},
		&Book{},
		&BorrowedBook{},
		&RefreshToken{},
	); err != nil {
		return fmt.Errorf("failed to run auto-migrations: %w", err)
	}

	log.Println("Migration database success")
	return nil
}

func HashPassword(password string, cost int) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(bytes), err
}

func SeedUser(db *gorm.DB) error {
	var count int64

	db.Model(User{}).Count(&count)
	if count == 0 {
		log.Println("Seeding initial user ...")
		hashedPassword, err := HashPassword("rVy%=o(,g}~NozE'", 10)

		if err != nil {
			return fmt.Errorf("failed to hash seed user password: %w", err)
		}

		seedUser := User{
			Username: "Test User",
			Email:    "4lL0y@example.com",
			Password: hashedPassword,
			Role:     "admin",
		}

		if result := db.Create(&seedUser); result.Error != nil {
			return fmt.Errorf("failed to seed initial user: %w", result.Error)
		}
		log.Println("Seeding initial user success")
	}

	return nil
}
