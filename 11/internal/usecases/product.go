package usecases

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"github.com/tigerbaboon/primo-world-test/internal/domains"
	"github.com/tigerbaboon/primo-world-test/internal/dto"
)

type ProductUsecase struct {
	productRepo domains.ProductRepository
	log         *zerolog.Logger
}

func NewProductUsecase(productRepo domains.ProductRepository, log *zerolog.Logger) *ProductUsecase {
	logger := log.With().Str("component", "product_usecase").Logger()
	return &ProductUsecase{
		productRepo: productRepo,
		log:         &logger,
	}
}

func (u *ProductUsecase) Create(ctx context.Context, payload dto.CreateProductRequest) (*dto.ProductResponse, error) {

	now := time.Now()
	product := &domains.Product{
		Name:        payload.Name,
		Description: payload.Description,
		Price:       payload.Price,
		SalePrice:   payload.SalePrice,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	data, err := u.productRepo.Create(ctx, product)
	if err != nil {
		if err == domains.ErrProductAlreadyExists {
			return nil, domains.ErrProductAlreadyExists
		}
		return nil, domains.WrapUsecaseError("create", err)
	}

	response := &dto.ProductResponse{
		ID:          data.ID,
		Name:        data.Name,
		Description: data.Description,
		Price:       data.Price,
		SalePrice:   data.SalePrice,
		CreatedAt:   data.CreatedAt,
		UpdatedAt:   data.UpdatedAt,
	}

	return response, nil
}

func (u *ProductUsecase) Update(ctx context.Context, id int64, payload dto.UpdateProductRequest) error {
	product, err := u.productRepo.GetByID(ctx, id)
	if err != nil {
		if err == domains.ErrProductNotFound {
			return domains.ErrProductNotFound
		}
		return domains.WrapUsecaseError("update", err)
	}

	if payload.Name != nil {
		product.Name = *payload.Name
	}
	if payload.Description != nil {
		if *payload.Description != "" {
			product.Description = payload.Description
		} else {
			product.Description = nil
		}
	}
	if payload.Price != nil {
		product.Price = *payload.Price
	}
	if payload.SalePrice != nil {
		if *payload.SalePrice != 0 {
			product.SalePrice = payload.SalePrice
		} else {
			product.SalePrice = nil
		}
	}
	product.UpdatedAt = time.Now()

	err = u.productRepo.Update(ctx, product)
	if err != nil {
		return domains.WrapUsecaseError("update", err)
	}

	return nil
}
