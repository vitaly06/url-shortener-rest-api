package handler

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/service"
)

type LinkHandler struct {
	linkService *service.LinkService
	baseURL     string
}

func NewLinkHandler(linkS *service.LinkService, baseURL string) *LinkHandler {
	return &LinkHandler{
		linkService: linkS,
		baseURL:     baseURL,
	}
}

func (h *LinkHandler) CreateLink(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)

	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req CreateLinkRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Link == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Ссылка обязательна для заполнения",
		})
	}

	createdLink, err := h.linkService.CreateLink(req.Link, userID)

	if err != nil {
		log.Printf("[ERROR] LinkService.CreateLink: %s", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"link": createdLink,
	})
}

func (h *LinkHandler) RedirectLink(c fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Неверный code",
		})
	}

	url, err := h.linkService.RedirectLink(code)

	if err != nil {
		if errors.Is(err, service.ErrLinkNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Ссылка не найдена",
			})
		}

		log.Printf("[ERROR] LinkService.RedirectLink: %s", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	return c.Redirect().To(url)
}

func (h *LinkHandler) LinkStatistic(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	code := c.Params("code")
	if code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Укажите код",
		})
	}

	period := c.Query("period")
	if period != "" && period != "day" && period != "week" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Неверно указан период",
		})
	}

	link, err := h.linkService.LinkStatistic(userID, code, period)

	if err != nil {
		if errors.Is(err, service.ErrLinkNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Ссылка не найдена",
			})
		}

		log.Printf("[ERROR] LinkService.LinkStatistic: %s", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	if period == "" {
		period = "all"
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"originalUrl": link.OriginalURL,
		"shortUrl":    h.baseURL + "/" + link.ShortCode,
		"period":      period,
		"clicksCount": len(link.Clicks),
	})

}

func (h *LinkHandler) GetUserLinks(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	links, err := h.linkService.GetUserLinks(userID)

	if err != nil {
		log.Printf("[ERROR] LinkService.GetUserLinks: %s", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Внутренняя ошибка сервера",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"links": links,
	})
}
