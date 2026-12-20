package handler

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func internalServerError(c fiber.Ctx, text string, err error) error {
	log.Printf("[ERROR] %s: %v", text, err)
	return errorResponse(c, 500, "Внутренняя ошибка сервера")
}

func errorResponse(c fiber.Ctx, status int, err string) error {
	return c.Status(status).JSON(fiber.Map{
		"error": err,
	})
}
