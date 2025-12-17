package router

import (
	"server-go-fiber/internal/handlers"
	"server-go-fiber/internal/middlewares"

	"github.com/gofiber/fiber/v2"
)

func registerBorrowRoutes(r fiber.Router, h *handlers.BorrowHandler) {
	b := r.Group("/borrow", middlewares.AdminOnly()...)
	b.Get("/", h.ListBorrowedBooks)
	b.Get("/stats", h.GetStats)
	b.Get("/:id", h.GetBorrowedBook)
	b.Post("/:id/borrow", h.BorrowBook)
	b.Post("/:id/return", h.ReturnBook)
}
