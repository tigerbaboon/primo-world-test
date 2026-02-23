package tests

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/tigerbaboon/primo-world-test/internal/domains"
	"github.com/tigerbaboon/primo-world-test/internal/repositories"
)

func TestProductRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()
	logger := zerolog.Nop()

	repo := repositories.NewProductRepository(db, &logger)

	product := &domains.Product{
		Name:      "Test Product",
		Price:     100.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO products`)).
		WithArgs(product.Name, product.Description, product.Price, product.SalePrice, product.CreatedAt, product.UpdatedAt).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	_, err = repo.Create(context.Background(), product)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), product.ID)
}

func TestProductRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()
	logger := zerolog.Nop()

	repo := repositories.NewProductRepository(db, &logger)

	updates := domains.Product{
		Name:  "Updated Name",
		Price: 75.0,
	}

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE products SET name = $1, description = $2, price = $3, sale_price = $4, updated_at = $5 WHERE id = $6`)).
		WithArgs(updates.Name, updates.Description, updates.Price, updates.SalePrice, updates.UpdatedAt, updates.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.Update(context.Background(), &updates)
	assert.NoError(t, err)
}
