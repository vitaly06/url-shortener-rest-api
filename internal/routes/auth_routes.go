package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/handler"
)

func AuthRoutes(router fiber.Router, handler *handler.AuthHandler) {
	router.Post("/auth/sign-up", handler.SignUp)
}
