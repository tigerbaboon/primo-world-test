package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/tigerbaboon/primo-world-test/internal/config"
	"github.com/tigerbaboon/primo-world-test/internal/handlers"
)

func InitInternalRoutes(app *fiber.App, cfg *config.Config, handlers *handlers.Handlers, log *zerolog.Logger) {

	product := app.Group("/product")
	product.Post("", handlers.ProductHandler.Create)
	product.Patch("/:id", handlers.ProductHandler.Update)

}
