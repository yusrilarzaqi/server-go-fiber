package router

import (
	"server-go-fiber/internal/handlers"
	"server-go-fiber/internal/middlewares"

	"github.com/gofiber/fiber/v2"
)

func registerUserRoutes(r fiber.Router, h *handlers.UserHandler) {
	u := r.Group("/users", middlewares.AdminOnly()...)
	u.Get("/", h.ListUsers)
	u.Post("/", h.CreateUser)
	u.Get("/:id", h.GetUser)
	u.Put("/:id", h.UpdateUser)
	u.Delete("/:id", h.DeleteUser)
}
