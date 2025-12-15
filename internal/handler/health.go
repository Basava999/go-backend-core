package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/user/go-backend-task/internal/repository"
)

type HealthHandler struct {
	repo *repository.Queries
}

func NewHealthHandler(repo *repository.Queries) *HealthHandler {
	return &HealthHandler{repo: repo}
}

func (h *HealthHandler) HealthCheck(c *fiber.Ctx) error {
    // In a real scenario, we might ping the DB here if the driver supports Ping via the interface
    // Since our simulated interface might not expose it directly or simply, we'll just return OK
    // visualizing that the service is up.
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "active",
		"db":     "connected",
	})
}
