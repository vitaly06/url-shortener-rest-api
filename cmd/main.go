package main

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/config"
)

func main() {
	cfg := config.Load()

	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello world!",
		})
	})

	fmt.Printf("App successfully started on port :%s\n", cfg.Port)
	app.Listen(":" + cfg.Port)
}
