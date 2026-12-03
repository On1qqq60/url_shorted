package handler

import (
	"sync/atomic"
	"time"
	"url/URL/internal/models"
	"url/URL/internal/service"

	"github.com/gofiber/fiber/v2"
)

type urlHandler struct {
	srv       service.URLService
	cliks     chan models.ClickStat
	jwtSecret string
	drop      *atomic.Int64
}

func NewURLHndler(s service.URLService, cliks chan models.ClickStat, drop *atomic.Int64, jwtSecret string) *urlHandler {
	return &urlHandler{
		srv:       s,
		cliks:     cliks,
		jwtSecret: jwtSecret,
		drop:      drop,
	}
}

func (h *urlHandler) CreateURLHandler(c *fiber.Ctx) error {
	var req models.CreateReqDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	claims := c.Locals("claims").(*models.Claims)

	id, shortURL, err := h.srv.CreateShortUrl(c.UserContext(), claims.ID, claims.Name, req.InputURL)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.CreateRespDTO{
		ID:         id,
		AuthorName: claims.Name,
		InputURL:   req.InputURL,
		ShortURL:   shortURL,
	})
}

func (h *urlHandler) FindAllURLFromUserHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*models.Claims)

	res, err := h.srv.GetAllUrlFromUser(c.UserContext(), claims.ID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	resp := make([]models.FindAllRespDTO, 0, len(res))
	for _, val := range res {
		resp = append(resp, models.FindAllRespDTO{
			ID:         val.ID,
			AuthorName: val.AuthorName,
			InputURL:   val.InputURL,
			ShortURL:   val.ShortURL,
		})
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

func (h *urlHandler) RedirectByShortURL(c *fiber.Ctx) error {
	code := c.Params("end")
	url, err := h.srv.GetInputURL(c.UserContext(), code)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	select {
	case h.cliks <- models.ClickStat{URLID: url.ID, Hour: time.Now().UTC().Truncate(time.Hour)}:
	default:
		h.drop.Add(1)
	}

	return c.Redirect(url.InputURL, fiber.StatusFound)
}

func (h *urlHandler) DeleteForeverHandler(c *fiber.Ctx) error {
	var req models.DeleteReqDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	claims := c.Locals("claims").(*models.Claims)

	err := h.srv.DeleteUrl(c.UserContext(), req.ID, claims.ID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{
		"Удаление": "Успешно",
	})
}

func (h *urlHandler) HiddenURLHandler(c *fiber.Ctx) error {
	var req models.UpdateReqDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	claims := c.Locals("claims").(*models.Claims)

	err := h.srv.UpdateUrl(c.UserContext(), req.ID, claims.ID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{
		"Скрытие URL": "Успешно",
	})
}

func (h *urlHandler) RedirectStatusHandler(c *fiber.Ctx) error {
	claims := c.Locals("claims").(*models.Claims)
	res, err := h.srv.StatusSrv(c.UserContext(), claims.ID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(res)
}
