package middleware

import (
	"strings"
	"url/URL/internal/jwt"

	"github.com/gofiber/fiber/v2"
)

func Auth(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "нет токена",
			})
		}

		claims, err := jwt.ValidateToken(strings.TrimPrefix(header, "Bearer "), secret)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "невалидный токен",
			})
		}

		c.Locals("claims", claims)
		return c.Next()
	}
}
