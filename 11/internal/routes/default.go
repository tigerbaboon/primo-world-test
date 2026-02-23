package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/tigerbaboon/primo-world-test/internal/config"
)

func InitDefaultRoutes(app *fiber.App, cfg *config.Config) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"name":   cfg.Server.Name,
			"status": "ok",
		})
	})
}
