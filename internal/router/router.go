package router

import (
	"errors"
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/handlers"
	"server-go-fiber/internal/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Dependencies struct {
	App *fiber.App
	DB  *gorm.DB
	Cfg *config.Config
}

func SetupRoutes(deps Dependencies) error {
	if deps.App == nil || deps.DB == nil || deps.Cfg == nil {
		return errors.New("Invalid dependencies")
	}

	// Init services
	authService := services.NewAuthService(deps.DB, deps.Cfg)
	userService := services.NewUserService(deps.DB, deps.Cfg)
	bookService := services.NewBookService(deps.DB)
	borrowService := services.NewBorrowService(deps.DB)

	// Init handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	bookHandler := handlers.NewBookHandler(bookService)
	borrowHandler := handlers.NewBorrowHandler(borrowService)

	// API group
	router := deps.App.Group(deps.Cfg.APIVersion)

	// Auth Group Routes
	registerAuthRoutes(router, authHandler)

	// User Group Routes
	registerUserRoutes(router, userHandler)

	// book route
	registerBookRoutes(router, bookHandler)

	// borrow route
	registerBorrowRoutes(router, borrowHandler)

	return nil
}
