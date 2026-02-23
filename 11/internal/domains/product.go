package domains

import (
	"context"
	"time"

	"github.com/tigerbaboon/primo-world-test/internal/dto"
)

type Product struct {
	ID          int64
	Name        string
	Description *string
	Price       float64
	SalePrice   *float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProductRepository interface {
	Create(ctx context.Context, product *Product) (*Product, error)
	Update(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id int64) (*Product, error)
}

type ProductUsecase interface {
	Create(ctx context.Context, payload dto.CreateProductRequest) (*dto.ProductResponse, error)
	Update(ctx context.Context, id int64, payload dto.UpdateProductRequest) error
}
