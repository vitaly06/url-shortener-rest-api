package handler

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/service"
)

type LinkHandler struct {
	linkService *service.LinkService
}

func NewLinkHandler(linkS *service.LinkService) *LinkHandler {
	return &LinkHandler{
		linkService: linkS,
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
