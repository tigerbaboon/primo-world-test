package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/tigerbaboon/primo-world-test/internal/config"
)

func Cors(cfg *config.Config) fiber.Handler {
	corsConfig := cors.Config{
		AllowOrigins:     strings.Join(cfg.CORS.AllowedOrigins, ", "),
		AllowMethods:     strings.Join(cfg.CORS.AllowedMethods, ", "),
		AllowHeaders:     strings.Join(cfg.CORS.AllowedHeaders, ", "),
		AllowCredentials: cfg.CORS.AllowedCredentials,
		MaxAge:           3600,
	}

	return cors.New(corsConfig)
}
