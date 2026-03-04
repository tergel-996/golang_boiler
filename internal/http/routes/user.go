package routes

import (
	"geni-core/internal/http/handlers"
	"geni-core/internal/utils/secure"

	"github.com/gofiber/fiber/v2"
)

func setupProtectedRoutes(api fiber.Router, h *handlers.Handlers, tokenService *secure.TokenService) {
	user := api.Group("/user")
	user.Use(handlers.AuthMiddleware(tokenService))
	user.Get("/me", h.Auth.MGetMe)
}
