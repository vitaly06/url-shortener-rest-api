package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/config"
	"github.com/vitaly06/url-shortener-rest-api/internal/database"
)

func main() {
	cfg := config.Load()

	_, err := database.ConnectDb(cfg.DbHost, cfg.DbUser, cfg.DbPassword, cfg.DbName, cfg.DbPort)

	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to the database: %v", err)
	}

	app := fiber.New()

	fmt.Printf("App successfully started on port :%s\n", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
