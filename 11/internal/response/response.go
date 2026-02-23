package response

import (
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/tigerbaboon/primo-world-test/internal/domains"
)

type Response[T any] struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
	// Message    string `json:"message"`
	Data T `json:"data,omitempty"`
}

type ErrorResponse struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
	// Message    string      `json:"message"`
	// Details    interface{} `json:"details,omitempty"`
}

func Success[T any](c *fiber.Ctx, data T) error {
	return c.Status(http.StatusOK).JSON(Response[T]{
		Successful: true,
		ErrorCode:  fmt.Sprintf("%d", http.StatusOK),
		// Message:    "success",
		Data: data,
	})
}

func SuccessEmpty(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(Response[any]{
		Successful: true,
		ErrorCode:  fmt.Sprintf("%d", http.StatusOK),
		// Message:    "success",
	})
}

func Error(c *fiber.Ctx, log *zerolog.Logger, err error) error {
	var apiErr *domains.ApiError

	if domains.IsAPIError(err) {
		apiErr = err.(*domains.ApiError)
	} else {
		apiErr = domains.NewInternalError(err)
		log.Error().Err(apiErr.Err).Msg(apiErr.Message)
	}

	return c.Status(apiErr.Code).JSON(ErrorResponse{
		Successful: false,
		ErrorCode:  fmt.Sprintf("%d", apiErr.Code),
		// Message:    apiErr.Message,
		// Details:    apiErr.Details,
	})
}
