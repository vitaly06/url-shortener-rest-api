package handler

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) SignUp(c fiber.Ctx) error {
	var req SignUpRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" || req.Repassword == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Все поля обязательны для заполнения",
		})
	}

	_, err := h.authService.SignUp(req.Email, req.Password, req.Repassword)

	if err != nil {
		if errors.Is(err, service.EmailAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Пользователь с данной почтой уже существует",
			})
		}

		if errors.Is(err, service.PasswordsNotCompare) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Пароли не совпадают",
			})
		}

		log.Printf("[ERROR] AuthService.SignUp: %s", err.Error())

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Регистрация прошла успешно",
	})
}
