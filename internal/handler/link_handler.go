package handler

import (
	"errors"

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
		return errorResponse(c, 401, "Unauthorized")
	}

	var req CreateLinkRequest

	if err := c.Bind().Body(&req); err != nil {
		return errorResponse(c, 400, "Invalid request body")
	}

	if req.Link == "" {
		return errorResponse(c, 400, "Ссылка обязательна для заполнения")
	}

	createdLink, err := h.linkService.CreateLink(req.Link, userID)

	if err != nil {
		return internalServerError(c, "LinkService.CreateLink", err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"link": createdLink,
	})
}

func (h *LinkHandler) RedirectLink(c fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return errorResponse(c, 400, "Неверный code")
	}

	url, err := h.linkService.RedirectLink(code)

	if err != nil {
		if errors.Is(err, service.ErrLinkNotFound) {
			return errorResponse(c, 404, "Ссылка не найдена")
		}

		return internalServerError(c, "LinkService.RedirectLink", err)
	}

	return c.Redirect().To(url)
}

func (h *LinkHandler) LinkStatistic(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return errorResponse(c, 401, "Unauthorized")
	}

	code := c.Params("code")
	if code == "" {
		return errorResponse(c, 400, "Укажите код")
	}

	period := c.Query("period")
	if period != "" && period != "day" && period != "week" {
		return errorResponse(c, 400, "Неверно указан период")
	}

	link, err := h.linkService.LinkStatistic(userID, code, period)

	if err != nil {
		if errors.Is(err, service.ErrLinkNotFound) {
			return errorResponse(c, 404, "Ссылка не найдена")
		}
		return internalServerError(c, "LinkService.LinkStatistic", err)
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
		return errorResponse(c, 401, "Unauthorized")
	}

	links, err := h.linkService.GetUserLinks(userID)

	if err != nil {
		return internalServerError(c, "LinkService.GetUserLinks", err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"links": links,
	})
}
