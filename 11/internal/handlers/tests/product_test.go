package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/tigerbaboon/primo-world-test/internal/dto"
	"github.com/tigerbaboon/primo-world-test/internal/handlers"
)

type MockProductUsecase struct {
	mock.Mock
}

func (m *MockProductUsecase) Create(ctx context.Context, payload dto.CreateProductRequest) (*dto.ProductResponse, error) {
	args := m.Called(ctx, payload)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ProductResponse), args.Error(1)
}

func (m *MockProductUsecase) Update(ctx context.Context, id int64, payload dto.UpdateProductRequest) error {
	args := m.Called(ctx, id, payload)
	return args.Error(0)
}

func TestProductHandler_Create(t *testing.T) {
	app := fiber.New()
	mockUsecase := new(MockProductUsecase)
	logger := zerolog.Nop()
	validate := validator.New()
	handler := handlers.NewProductHandler(mockUsecase, &logger, validate)

	app.Post("/product", handler.Create)

	reqPayload := dto.CreateProductRequest{
		Name:  "Test",
		Price: 100,
	}
	body, _ := json.Marshal(reqPayload)

	mockUsecase.On("Create", mock.Anything, mock.AnythingOfType("dto.CreateProductRequest")).
		Return(&dto.ProductResponse{ID: 1}, nil)

	req := httptest.NewRequest("POST", "/product", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestProductHandler_Update(t *testing.T) {
	app := fiber.New()
	mockUsecase := new(MockProductUsecase)
	logger := zerolog.Nop()
	validate := validator.New()
	handler := handlers.NewProductHandler(mockUsecase, &logger, validate)

	app.Patch("/product/:id", handler.Update)

	updates := map[string]interface{}{"name": "Updated"}
	body, _ := json.Marshal(updates)

	mockUsecase.On("Update", mock.Anything, int64(1), mock.Anything).
		Return(nil)

	req := httptest.NewRequest("PATCH", "/product/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}
