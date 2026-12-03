package handler

import (
	"url/USER/internal/jwt"
	"url/USER/internal/models"
	"url/USER/internal/service"

	"github.com/gofiber/fiber/v2"
)

type userHandler struct {
	s         service.UserService
	jwtSecret string
}

func NewUserHandler(s service.UserService, jwtSecret string) *userHandler {
	return &userHandler{s: s, jwtSecret: jwtSecret}
}

func (s *userHandler) LoginHandler(c *fiber.Ctx) error {
	var req models.LoginUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	err, role, id, name := s.s.Login(c.UserContext(), req.Name, req.Password)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	token, err := jwt.GenerateToken(id, name, role, s.jwtSecret)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"Вы вошли в аккаунт: ": req.Name,
		"Token":                token,
	})
}

func (s *userHandler) RegisterHandler(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	if len(req.Name) <= 2 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Длина имени должна быть больше 2",
		})
	}
	if len(req.Password) <= 7 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Длина пароля должна быть больше 7",
		})
	}
	if req.Role != "admin" && req.Role != "user" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Нет соответствующей роли",
		})
	}

	err := s.s.Register(c.UserContext(), req.Name, req.Password, req.Role)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.UserResponse{
		Name: req.Name,
	})
}

func (s *userHandler) Health(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"health": "ok"})
}
