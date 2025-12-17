package main

import (
	"log"
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/database"
	"server-go-fiber/internal/router"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func mount() (*config.Config, *gorm.DB) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	cfg := config.LoadConfig()

	db, err := database.ConnectDatabase(cfg.DatabaseURL, cfg.MaxLifeTime)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// if err := database.RunMigration(db); err != nil {
	// 	log.Fatalf("Failed to run migration: %v", err)
	// }

	// Redis
	// valkey := redis.NewClient(&redis.Options{
	// 	Addr:         cfg.RedisHost + ":" + cfg.RedisPort,
	// 	Password:     cfg.RedisPassword,
	// 	DB:           0,
	// 	DialTimeout:  5 * time.Second,
	// 	ReadTimeout:  3 * time.Second,
	// 	WriteTimeout: 3 * time.Second,
	// })

	return cfg, db
}

func run(cfg *config.Config, db *gorm.DB) *fiber.App {
	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			message := "Internal Server Error"

			// Extract status code jika ada
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				message = e.Message
			}

			log.Printf("[%s] %s %s - Error: %v",
				time.Now().Format(time.RFC3339),
				c.Method(),
				c.Path(),
				err,
			)

			return c.Status(code).JSON(fiber.Map{
				"ok":        false,
				"code":      code,
				"timestamp": time.Now().Format(time.RFC3339),
				"message":   message,
				"error":     err.Error(),
			})
		},
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowOrigin,
		AllowCredentials: true,
	}))
	app.Use(recover.New())
	app.Use(logger.New())

	router.SetupRoutes(router.Dependencies{
		App: app,
		DB:  db,
		Cfg: cfg,
	})

	log.Printf("Starting server on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))

	return app
}

func migrate(db *gorm.DB) {
	if err := database.RunMigration(db); err != nil {
		log.Fatalf("Failed to run migration: %v", err)
	}
}
