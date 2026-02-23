package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/tigerbaboon/primo-world-test/internal/domains"
	"github.com/tigerbaboon/primo-world-test/internal/dto"
	"github.com/tigerbaboon/primo-world-test/internal/response"
)

type ProductHandler struct {
	productUsecase domains.ProductUsecase
	log            *zerolog.Logger
	validate       *validator.Validate
}

func NewProductHandler(productUsecase domains.ProductUsecase, log *zerolog.Logger, validate *validator.Validate) *ProductHandler {
	logger := log.With().Str("component", "product_handler").Logger()
	return &ProductHandler{
		productUsecase: productUsecase,
		log:            &logger,
		validate:       validate,
	}
}

// Create godoc
// @Summary Create a new product
// @Description Create a new product with the input payload
// @Tags product
// @Accept json
// @Produce json
// @Param product body dto.CreateProductRequest true "Product Create Request"
// @Success 200 {object} response.SwagResponse{Data=dto.ProductResponse}
// @Router /product [post]
func (h *ProductHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, h.log, domains.NewValidateFormError(err))
	}

	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, h.log, domains.NewValidateFormError(err))
	}

	data, err := h.productUsecase.Create(c.Context(), req)
	if err != nil {
		return response.Error(c, h.log, err)
	}

	return response.Success(c, data)
}

// Update godoc
// @Summary Update a product
// @Description Update a product with the input payload (partial update)
// @Tags product
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param product body dto.UpdateProductRequest true "Product Update Request"
// @Success 200 {object} response.SwagEmptyResponse
// @Router /product/{id} [patch]
func (h *ProductHandler) Update(c *fiber.Ctx) error {
	var id dto.GetProductByIDRequest
	if err := c.ParamsParser(&id); err != nil {
		return response.Error(c, h.log, domains.NewValidateFormError(err))
	}

	var req dto.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, h.log, domains.NewValidateFormError(err))
	}

	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, h.log, domains.NewValidateFormError(err))
	}

	err := h.productUsecase.Update(c.Context(), id.ID, req)
	if err != nil {
		return response.Error(c, h.log, err)
	}

	return response.SuccessEmpty(c)
}
