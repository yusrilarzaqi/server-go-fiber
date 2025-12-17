package handlers

import (
	"server-go-fiber/internal/services"
	"server-go-fiber/internal/utils"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	AuthService *services.AuthService
	Validator   *validator.Validate
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
		Validator:   validator.New(),
	}
}

type RegisterRequest struct {
	Username string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	req := new(RegisterRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validator.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	user, err := h.AuthService.Register(req.Username, req.Email, req.Password)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusCreated, fiber.Map{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	req := new(LoginRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validator.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	user, accessToken, refreshToken, expiresAt, err := h.AuthService.Login(req.Email, req.Password)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	response := fiber.Map{
		"user": fiber.Map{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_at":    expiresAt.Format(time.RFC3339),
	}

	return utils.SendSuccess(c, fiber.StatusOK, response)
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	req := new(RefreshRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validator.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	accessToken, expiresAt, err := h.AuthService.RefreshToken(req.RefreshToken)
	if err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	response := fiber.Map{
		"access_token": accessToken,
		"expires_at":   int(time.Until(expiresAt).Seconds()),
		"token_type":   "Bearer",
	}

	return utils.SendSuccess(c, fiber.StatusOK, response)
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	req := new(LogoutRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validator.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	if err := h.AuthService.Logout(req.RefreshToken); err != nil {
		return utils.SendErrorFromFiber(c, err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Successfully logged out")
}

func (h *AuthHandler) LogoutAll(c *fiber.Ctx) error {
	req := new(LogoutRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.Validator.Struct(req); err != nil {
		return utils.SendValidationError(c, err)
	}

	refreshToken, err := h.AuthService.TokenService.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return utils.SendError(c, fiber.StatusUnauthorized, "User already logged out")
	}

	if err := h.AuthService.TokenService.RevokeAllUserTokens(refreshToken.UserID); err != nil {
		return utils.SendError(c, fiber.StatusUnauthorized, "Failed to revoke tokens")
	}

	return utils.SendSuccess(c, fiber.StatusOK, refreshToken.User.Username)

}
