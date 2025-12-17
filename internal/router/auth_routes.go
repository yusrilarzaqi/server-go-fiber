package router

import (
	"server-go-fiber/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func registerAuthRoutes(r fiber.Router, h *handlers.AuthHandler) {
	auth := r.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/logout", h.Logout)
	auth.Post("/refresh", h.RefreshToken)
	auth.Post("/logout-all", h.LogoutAll)
}
