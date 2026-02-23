package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/gofiber/swagger"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
	_ "github.com/tigerbaboon/primo-world-test/docs"
	"github.com/tigerbaboon/primo-world-test/internal/adapter"
	"github.com/tigerbaboon/primo-world-test/internal/config"
	"github.com/tigerbaboon/primo-world-test/internal/handlers"
	"github.com/tigerbaboon/primo-world-test/internal/middlewares"
	"github.com/tigerbaboon/primo-world-test/internal/repositories"
	"github.com/tigerbaboon/primo-world-test/internal/routes"
	"github.com/tigerbaboon/primo-world-test/internal/usecases"
)

// @title Product API
// @version 1.0
// @description This is a sample server product server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:3000
// @BasePath /

func main() {
	cfg := config.LoadConfig()

	log := setupLogger(cfg)

	log.Info().Msg(cfg.Server.Name + " is starting...")

	app := setupRouters(cfg, log)

	gracefullyStopServer(app, log)

}

func setupLogger(cfg *config.Config) *zerolog.Logger {

	var logger zerolog.Logger

	switch cfg.Server.Environment {
	case "development":
		prettyWriter := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
		logger = zerolog.New(prettyWriter).With().Timestamp().Caller().Logger()
	default:
		logger = zerolog.New(os.Stdout).With().Timestamp().Str("service", cfg.Server.Name).Logger()
	}

	switch cfg.Logging.Level {
	case "debug":
		logger = logger.Level(zerolog.DebugLevel)
	case "error":
		logger = logger.Level(zerolog.ErrorLevel)
	default:
		logger = logger.Level(zerolog.InfoLevel)
	}

	return &logger
}

func setupRouters(cfg *config.Config, log *zerolog.Logger) *fiber.App {
	log.Info().Msg("Starting HTTP server")

	app := fiber.New(fiber.Config{
		AppName: cfg.Server.Name,
	})

	app.Use(middlewares.Cors(cfg))

	app.Get("/api-docs/*", fiberSwagger.New(fiberSwagger.Config{
		Title: "API Docs",
	}))

	handlers, err := setupDependencies(cfg, log)
	if err != nil {
		log.Fatal().Msg("Failed to setup dependencies: " + err.Error())
	}

	routes.InitDefaultRoutes(app, cfg)
	routes.InitInternalRoutes(app, cfg, handlers, log)

	go func() {
		addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
		log.Info().Msg("Server listening on " + addr)
		if err := app.Listen(addr); err != nil {
			log.Fatal().Msg("Failed to start server: " + err.Error())
		}
	}()

	return app

}

func setupDependencies(cfg *config.Config, log *zerolog.Logger) (*handlers.Handlers, error) {

	db, err := adapter.NewDatabase(cfg)
	if err != nil {
		return nil, err
	}

	validate := validator.New()

	productRepo := repositories.NewProductRepository(db, log)
	productUsecase := usecases.NewProductUsecase(productRepo, log)
	productHandler := handlers.NewProductHandler(productUsecase, log, validate)

	handlers := handlers.NewHandlers(productHandler)

	return handlers, nil
}

func gracefullyStopServer(app *fiber.App, log *zerolog.Logger) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	<-sigChan

	log.Info().Msg("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Error().Err(err).Msg("error during shutdown")
	}

	log.Info().Msg("Server stopped")
}
