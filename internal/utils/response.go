package utils

import (
	"errors"
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func SendSuccess(c *fiber.Ctx, status int, data any) error {
	if data == nil {
		return c.Status(status).JSON(fiber.Map{
			"ok": true,
		})
	}

	return c.Status(status).JSON(fiber.Map{
		"ok":   true,
		"data": data,
	})
}

func SendError(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"ok": false,
		"error": fiber.Map{
			"code":    status,
			"message": message,
		},
	})
}

func SendErrorFromFiber(c *fiber.Ctx, err error) error {
	var fiberError *fiber.Error
	if errors.As(err, &fiberError) {
		return SendError(c, fiberError.Code, fiberError.Message)
	}

	log.Println(err)

	var validationError *validator.ValidationErrors
	if errors.As(err, &validationError) {
		return SendValidationError(c, validationError)
	}

	return SendError(c, fiber.StatusInternalServerError, err.Error())
}

func SendValidationError(c *fiber.Ctx, err error) error {
	var v validator.ValidationErrors

	if errors.As(err, &v) {
		errorMessage := make(map[string]string)
		for _, fe := range v {
			errorMessage[fe.Field()] = getErrorMessage(fe)
		}
		return c.Status(400).JSON(fiber.Map{
			"ok": false,
			"error": fiber.Map{
				"code":    fiber.StatusBadRequest,
				"message": "Validation failed",
				"details": errorMessage,
			},
		})
	}

	return SendError(c, fiber.StatusBadRequest, "Validation failed")
}

func getErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Minimum length should be " + fe.Param() + " characters long"
	case "max":
		return "Maximum length should be " + fe.Param() + " characters long"
	default:
		return "Validation failed on '" + fe.Tag() + "' field"
	}
}

func GetUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return uuid.UUID{}, fiber.NewError(fiber.StatusUnauthorized, "User ID not found in context")
	}

	return userID, nil
}
