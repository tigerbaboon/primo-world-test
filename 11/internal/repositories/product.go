package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/rs/zerolog"
	"github.com/tigerbaboon/primo-world-test/internal/domains"
)

type ProductRepository struct {
	db  *sql.DB
	log *zerolog.Logger
}

func NewProductRepository(db *sql.DB, log *zerolog.Logger) *ProductRepository {
	logger := log.With().Str("component", "product_repository").Logger()
	return &ProductRepository{
		db:  db,
		log: &logger,
	}
}

func (r *ProductRepository) Create(ctx context.Context, product *domains.Product) (*domains.Product, error) {
	query := `INSERT INTO products (
			name,
			description,
			price,
			sale_price,
			created_at,
			updated_at
		) 
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	exec := getDB(ctx, r.db)

	err := exec.QueryRowContext(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.SalePrice,
		product.CreatedAt,
		product.UpdatedAt,
	).Scan(&product.ID)
	if err != nil {
		if ok := errors.As(err, &mysqlErr); ok {
			if mysqlErr.Number == 1062 {
				return nil, domains.ErrProductAlreadyExists
			}
		}
		return nil, domains.WrapRepoError("create", err)
	}

	return product, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *domains.Product) error {

	query := `UPDATE products SET
		name = $1,
		description = $2,
		price = $3,
		sale_price = $4,
		updated_at = $5
	WHERE id = $6`

	exec := getDB(ctx, r.db)

	result, err := exec.ExecContext(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.SalePrice,
		product.UpdatedAt,
		product.ID,
	)
	if err != nil {

		if ok := errors.As(err, &mysqlErr); ok {
			if mysqlErr.Number == 1062 {
				return domains.ErrProductAlreadyExists
			}
		}
		return domains.WrapRepoError("update", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return domains.WrapRepoError("update -> get rows affected", err)
	}

	if rows == 0 {
		return domains.ErrProductNotFound
	}

	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*domains.Product, error) {
	query := `SELECT id, name, description, price, sale_price, created_at, updated_at FROM products WHERE id = $1`

	exec := getDB(ctx, r.db)

	row := exec.QueryRowContext(ctx, query, id)

	var product domains.Product
	err := row.Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.SalePrice,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domains.ErrProductNotFound
		}
		return nil, domains.WrapRepoError("get by id", err)
	}

	return &product, nil
}
