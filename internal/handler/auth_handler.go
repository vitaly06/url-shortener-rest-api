package handler

import (
	"errors"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/vitaly06/url-shortener-rest-api/internal/repository"
	"github.com/vitaly06/url-shortener-rest-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	accessTTL   time.Duration
	refreshTTL  time.Duration
}

func NewAuthHandler(authService *service.AuthService, accessTTL, refreshTTL time.Duration) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		accessTTL:   accessTTL,
		refreshTTL:  refreshTTL,
	}
}

func (h *AuthHandler) setAuthCookies(c fiber.Ctx, tokens *service.TokenPair) {
	now := time.Now()

	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    tokens.AccessToken,
		HTTPOnly: true,
		SameSite: "Lax",
		Expires:  now.Add(h.accessTTL),
		MaxAge:   int(h.accessTTL.Seconds()),
		Path:     "/",
	})

	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		HTTPOnly: true,
		SameSite: "Lax",
		Expires:  now.Add(h.refreshTTL),
		MaxAge:   int(h.refreshTTL.Seconds()),
		Path:     "/auth",
	})
}

func (h *AuthHandler) clearAuthCookies(c fiber.Ctx) {
	expired := time.Unix(0, 0)

	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    "",
		HTTPOnly: true,
		SameSite: "Lax",
		Expires:  expired,
		MaxAge:   -1,
		Path:     "/",
	})

	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		HTTPOnly: true,
		SameSite: "Lax",
		Expires:  expired,
		MaxAge:   -1,
		Path:     "/auth",
	})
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
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Пользователь с данной почтой уже существует",
			})
		}

		if errors.Is(err, service.ErrPasswordsNotCompare) {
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

func (h *AuthHandler) SignIn(c fiber.Ctx) error {
	var req SignInRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Все поля обязательны для заполнения",
		})
	}

	tokens, err := h.authService.SignIn(c.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrLoginOrPassword) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Неверный логин или пароль",
			})
		}

		log.Printf("[ERROR] AuthService.SignIn: %s", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	h.setAuthCookies(c, tokens)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Успешная авторизация",
	})
}

func (h *AuthHandler) Refresh(c fiber.Ctx) error {
	refreshToken := c.Cookies("refresh_token")
	if refreshToken == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Refresh token is missing",
		})
	}

	tokens, err := h.authService.Refresh(c.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			h.clearAuthCookies(c)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid or expired refresh token",
			})
		}

		log.Printf("[ERROR] AuthService.Refresh: %s", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	h.setAuthCookies(c, tokens)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Токены обновлены",
	})
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	refreshToken := c.Cookies("refresh_token")
	if refreshToken != "" {
		if err := h.authService.Logout(c.Context(), refreshToken); err != nil {
			log.Printf("[ERROR] AuthService.Logout: %s", err.Error())
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Внутренняя ошибка сервера",
			})
		}
	}

	h.clearAuthCookies(c)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Выход выполнен успешно",
	})
}
