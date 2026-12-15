package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/config"
	"github.com/vitaly06/url-shortener-rest-api/internal/database"
	"github.com/vitaly06/url-shortener-rest-api/internal/handler"
	"github.com/vitaly06/url-shortener-rest-api/internal/repository"
	"github.com/vitaly06/url-shortener-rest-api/internal/routes"
	"github.com/vitaly06/url-shortener-rest-api/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.ConnectDb(cfg.DbHost, cfg.DbUser, cfg.DbPassword, cfg.DbName, cfg.DbPort)

	if err != nil {
		log.Fatalf("[ERROR] Failed to connect to the database: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Printf("[WARNING] Не удалось выполнить автомиграцию: %v", err)
	}

	app := fiber.New()

	// User module
	userR := repository.NewUserRepository(db)

	// Auth module
	authS := service.NewAuthService(userR)
	authH := handler.NewAuthHandler(authS)

	// Routes
	routes.AuthRoutes(app, authH)

	fmt.Printf("App successfully started on port :%s\n", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
