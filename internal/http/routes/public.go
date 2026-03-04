package routes

import (
	"geni-core/internal/http/handlers"

	"github.com/gofiber/fiber/v2"
)

func setupPublicRoutes(api fiber.Router, h *handlers.Handlers) {
	auth := api.Group("/auth")
	auth.Post("/register", h.Auth.MRegister)
	auth.Post("/login", h.Auth.MLogin)
}
