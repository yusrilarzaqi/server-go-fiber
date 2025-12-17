package middlewares

import (
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/database"
	"server-go-fiber/internal/tokens"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func AdminOnly() []fiber.Handler {
	return []fiber.Handler{
		AuthMiddleware(),
		RoleMiddleware(database.RoleAdmin),
	}
}

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"ok":    false,
				"error": "Missing or invalid Authorization header",
			})
		}

		tokenString := authHeader[7:]
		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"ok":    false,
				"error": "Token is Empty",
			})
		}

		claims, err := tokens.VerifyAccessToken(tokenString, config.LoadConfig().JWTAccessSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"ok":    false,
				"error": "Invlaid Token Or Exired token",
			})
		}

		c.Locals("user_id", claims["user_id"])
		c.Locals("email", claims["email"])
		c.Locals("role", claims["role"])

		return c.Next()
	}
}

func RoleMiddleware(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, ok := c.Locals("role").(string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"ok":    false,
				"error": "Access denied",
			})
		}

		if slices.Contains(allowedRoles, userRole) {
			return c.Next()
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"ok":    false,
			"error": "Insufficient permissions",
		})
	}
}
