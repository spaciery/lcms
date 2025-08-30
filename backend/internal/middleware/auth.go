package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

func AuthMiddleware(authService *services.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Try Authorization header
		authHeader := c.Get("Authorization")
		var tokenString string
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			// 2. Try cookie
			tokenString = c.Cookies("token")
		}

		if tokenString == "" {
			return c.Status(401).JSON(utils.ErrorResponse("Authentication required"))
		}

		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			return c.Status(401).JSON(utils.ErrorResponse("Invalid or expired token"))
		}

		// Save into request context
		c.Locals("user_id", claims.UserID)
		c.Locals("user_role", claims.Role)
		return c.Next()
	}
}

func AdminOnly(c *fiber.Ctx) error {
	userRole := c.Locals("user_role").(string)
	if userRole != "admin" {
		return c.Status(403).JSON(utils.ErrorResponse("Admin access required"))
	}
	return c.Next()
}
