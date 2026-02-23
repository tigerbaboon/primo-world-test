package dto

import "time"

type CreateProductRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description *string  `json:"description" `
	SalePrice   *float64 `json:"sale_price" `
	Price       float64  `json:"price" validate:"required"`
}

type UpdateProductRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       *float64 `json:"price"`
}

type GetProductByIDRequest struct {
	ID int64 `uri:"id" validate:"required"`
}

type ProductResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Price       float64   `json:"price"`
	SalePrice   *float64  `json:"sale_price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
