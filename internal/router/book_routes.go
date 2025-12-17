package router

import (
	"server-go-fiber/internal/handlers"
	"server-go-fiber/internal/middlewares"

	"github.com/gofiber/fiber/v2"
)

func registerBookRoutes(r fiber.Router, h *handlers.BookHandler) {
	b := r.Group("/books", middlewares.AdminOnly()...)
	b.Get("/", h.ListBooks)
	b.Get("/stats", h.GetStats)
	b.Post("/", h.CreateBook)
	b.Get("/:id", h.GetBook)
	b.Put("/:id", h.UpdateBook)
	b.Delete("/:id", h.DeleteBook)
}
