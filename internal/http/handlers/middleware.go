package handlers

import (
	"log/slog"
	"strings"

	"geni-core/internal/http/models"
	"geni-core/internal/utils"
	"geni-core/internal/utils/secure"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(tokenService *secure.TokenService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			slog.Warn("authentication failed - missing authorization header", slog.String("path", c.Path()))
			return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
				Error:   utils.ErrUnauthorized,
				Message: "missing authorization header",
			})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			slog.Warn("authentication failed - invalid authorization format", slog.String("path", c.Path()))
			return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
				Error:   utils.ErrUnauthorized,
				Message: "invalid authorization format",
			})
		}

		claims, err := tokenService.ValidateToken(parts[1])
		if err != nil {
			slog.Warn("authentication failed - invalid token", slog.Any("err", err), slog.String("path", c.Path()))
			return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
				Error:   utils.ErrInvalidToken,
				Message: err.Error(),
			})
		}

		c.Locals(utils.ContextKeyUserID, claims.UserID)
		c.Locals(utils.ContextKeyEmail, claims.Email)
		c.Locals(utils.ContextKeyUserType, claims.UserType)

		return c.Next()
	}
}
