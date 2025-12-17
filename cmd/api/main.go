package main

import (
	"log"
	"os"
)

func main() {
	cfg, db := mount()

	app := run(cfg, db)

	if err := app.Listen(""); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	if len(os.Args) > 0 {
		switch os.Args[1] {
		case "migrate":
			migrate(db)
		}
	}

}

// func main() {
// 	// Load environment
// 	if err := godotenv.Load(); err != nil {
// 		log.Println("No .env file found")
// 	}
//
// 	// config
// 	cfg := config.LoadConfig()
//
// 	// connect db
// 	db, err := database.ConnectDatabase(cfg.DatabaseURL, cfg.MaxLifeTime)
// 	if err != nil {
// 		log.Fatalf("Failed to connect to database: %v", err)
// 	}
//
// 	// migrate
// 	if err := database.RunMigration(db); err != nil {
// 		log.Fatalf("Failed to migrate database: %v", err)
// 	}
//
// 	// setup fiber
// 	app := fiber.New(fiber.Config{
// 		ReadTimeout:  5 * time.Second,
// 		WriteTimeout: 5 * time.Second,
// 		IdleTimeout:  5 * time.Second,
// 		ErrorHandler: func(c *fiber.Ctx, err error) error {
// 			code := fiber.StatusInternalServerError
//
// 			if e, ok := err.(*fiber.Error); ok {
// 				code = e.Code
// 			}
//
// 			log.Printf("Error: %v\n", err)
//
// 			return c.Status(code).JSON(fiber.Map{
// 				"ok": false,
// 				"error": fiber.Map{
// 					"code":    code,
// 					"message": "Internal server error",
// 				},
// 			})
// 		},
// 	})
//
// 	// middleware
// 	app.Use(cors.New(cors.Config{
// 		AllowOrigins:     "http://localhost:5173",
// 		AllowCredentials: true,
// 	}))
// 	app.Use(recover.New())
// 	app.Use(logger.New())
//
// 	// router
// 	router.SetupRoutes(app, db, cfg)
//
// 	// start server
// 	port := cfg.Port
// 	if port == "" {
// 		port = "8080"
// 	}
//
// 	log.Printf("Start server on localhost:%s", port)
//
// 	if err := app.Listen(":" + port); err != nil {
// 		log.Fatalf("Failed to start server: %v", err)
// 	}
// }
