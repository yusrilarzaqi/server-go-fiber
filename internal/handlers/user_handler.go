package handlers

import (
	"server-go-fiber/internal/services"
	"server-go-fiber/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	UserService *services.UserService
	Validate    *validator.Validate
}

type UpdateUserRequest struct {
	Username string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Role     string `json:"role" validate:"required"`
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		UserService: userService,
		Validate:    validator.New(),
	}
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "10"))

	if page < 1 {
		page = 1
	}

	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	users, total, err := h.UserService.ListUsers(page, pageSize)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, 200, fiber.Map{
		"users": users,
		"meta": fiber.Map{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id := c.Params("id")

	user, err := h.UserService.GetUser(id)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, 200, fiber.Map{
		"user": user,
	})
}

type CreateUserRequest struct {
	Username string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Role     string `json:"role" validate:"required"`
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	req := new(CreateUserRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validate.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	user, err := h.UserService.CreateUser(req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, 201, fiber.Map{
		"user": user,
	})
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")

	req := new(UpdateUserRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validate.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	user, err := h.UserService.UpdateUser(id, req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, 200, fiber.Map{
		"user": user,
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.UserService.DeleteUser(id); err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, 200, "User deleted successfully")
}
