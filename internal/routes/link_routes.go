package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/handler"
	"github.com/vitaly06/url-shortener-rest-api/internal/middleware"
)

func LinkRoutes(router fiber.Router, handler *handler.LinkHandler, JwtSecret string) {
	router.Post("/code/create", middleware.AuthRequired(JwtSecret), handler.CreateLink)
	router.Get("/links/:code/statistic", middleware.AuthRequired(JwtSecret), handler.LinkStatistic)
	router.Get("/links", middleware.AuthRequired(JwtSecret), handler.GetUserLinks)
	router.Get("/:code", handler.RedirectLink)
}
