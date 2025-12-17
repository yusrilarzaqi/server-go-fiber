package handlers

import (
	"fmt"
	"log"
	"server-go-fiber/internal/services"
	"server-go-fiber/internal/types"
	"server-go-fiber/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type BorrowHandler struct {
	BorrowService *services.BorrowService
	Validate      *validator.Validate
}

func NewBorrowHandler(borrow *services.BorrowService) *BorrowHandler {
	return &BorrowHandler{
		BorrowService: borrow,
		Validate:      validator.New(),
	}
}

type BorrowRequest struct {
	UserID  uuid.UUID `json:"user_id" validate:"required"`
	DueDate string    `json:"due_date"`
}

func (h *BorrowHandler) ListBorrowedBooks(c *fiber.Ctx) error {
	// Query
	var query types.ListBorrowParams
	if err := c.QueryParser(&query); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid query parameters")
	}

	log.Printf("query: %v\n", query)

	borrowBook, meta, err := h.BorrowService.ListBorrowedBooks(query)
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to list borrowed books")
	}
	return utils.SendSuccess(c, fiber.StatusOK, map[string]any{
		"borrow": borrowBook,
		"meta":   meta,
	})
}

func (h *BorrowHandler) BorrowBook(c *fiber.Ctx) error {
	id := c.Params("id")

	req := new(BorrowRequest)

	if err := c.BodyParser(req); err != nil {
		log.Printf("Validation Error: %v", err)
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validate.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	parsedID := uuid.MustParse(id)

	book, err := h.BorrowService.BorrowBook(parsedID, req.UserID, req.DueDate)
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error())
	}

	msg := fmt.Sprintf("Book %s borrowed successfully", book.Title)

	return utils.SendSuccess(c, fiber.StatusOK, msg)
}

func (h *BorrowHandler) ReturnBook(c *fiber.Ctx) error {
	id := c.Params("id")

	response, err := h.BorrowService.ReturnBook(id)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	log.Println(response.Book.Title)
	log.Println(response.Overdue.OverdueDays)
	log.Println(response.Overdue.FineAmount)

	msg := fmt.Sprintf("Book \"%s\" borrowed successfully", response.Book.Title)

	return utils.SendSuccess(c, fiber.StatusOK, msg)
}

func (h *BorrowHandler) GetBorrowedBook(c *fiber.Ctx) error {
	return nil
}

func (h *BorrowHandler) GetStats(c *fiber.Ctx) error {
	search := c.Query("search")

	stats, err := h.BorrowService.GetStats(search)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, stats)
}
