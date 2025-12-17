package handlers

import (
	"server-go-fiber/internal/services"
	"server-go-fiber/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type BookHandler struct {
	BookService *services.BookService
	Validate    *validator.Validate
}

type CreateBookRequest struct {
	Title  string `json:"title" validate:"required"`
	Author string `json:"author" validate:"required"`
	Cover  string `json:"cover"`
}

type UpdateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Cover  string `json:"cover"`
}

func NewBookHandler(book *services.BookService) *BookHandler {
	return &BookHandler{
		BookService: book,
		Validate:    validator.New(),
	}
}

func (h *BookHandler) ListBooks(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "10"))

	search := c.Query("search")
	sortBy := c.Query("sort_by")
	orderBy := c.Query("order_by")
	status := c.Query("status")

	if page < 1 {
		page = 1
	}

	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	books, total, err := h.BookService.ListBooks(page, pageSize, search, sortBy, orderBy, status)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, fiber.Map{
		"books": books,
		"meta": fiber.Map{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

func (h *BookHandler) GetBook(c *fiber.Ctx) error {
	id := c.Params("id")

	book, err := h.BookService.GetBookByID(id)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, book)
}

func (h *BookHandler) CreateBook(c *fiber.Ctx) error {
	req := new(CreateBookRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	img, err := c.FormFile("cover")
	if err == nil {
		req.Cover = img.Filename
	}

	if err := h.Validate.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	book, err := h.BookService.CreateBook(req.Title, req.Author, req.Cover)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusCreated, book)
}

func (h *BookHandler) UpdateBook(c *fiber.Ctx) error {
	id := c.Params("id")
	req := new(UpdateBookRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validate.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	book, err := h.BookService.UpdateBook(id, req.Title, req.Author, req.Cover)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, book)
}

func (h *BookHandler) DeleteBook(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.Validate.Var(id, "required"); err != nil {
		return utils.SendValidationError(c, err)
	}

	if err := h.BookService.DeleteBook(id); err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, nil)
}

func (h *BookHandler) GetStats(c *fiber.Ctx) error {
	search := c.Query("search")

	stats, err := h.BookService.GetStats(search)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, stats)
}
