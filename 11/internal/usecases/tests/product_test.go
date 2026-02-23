package tests

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/tigerbaboon/primo-world-test/internal/domains"
	"github.com/tigerbaboon/primo-world-test/internal/dto"
	"github.com/tigerbaboon/primo-world-test/internal/usecases"
)

type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) Create(ctx context.Context, product *domains.Product) (*domains.Product, error) {
	args := m.Called(ctx, product)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domains.Product), args.Error(1)
}

func (m *MockProductRepository) Update(ctx context.Context, product *domains.Product) error {
	args := m.Called(ctx, product)
	return args.Error(0)
}

func (m *MockProductRepository) GetByID(ctx context.Context, id int64) (*domains.Product, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domains.Product), args.Error(1)
}

func (m *MockProductRepository) Patch(ctx context.Context, id int64, updates map[string]interface{}) error {
	args := m.Called(ctx, id, updates)
	return args.Error(0)
}

func TestProductUsecase_Create(t *testing.T) {
	mockRepo := new(MockProductRepository)
	logger := zerolog.Nop()
	uc := usecases.NewProductUsecase(mockRepo, &logger)

	req := dto.CreateProductRequest{
		Name:  "Test",
		Price: 50.0,
	}

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domains.Product")).Return(&domains.Product{ID: 1}, nil)

	res, err := uc.Create(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, res)
}

func TestProductUsecase_Update(t *testing.T) {
	mockRepo := new(MockProductRepository)
	logger := zerolog.Nop()
	uc := usecases.NewProductUsecase(mockRepo, &logger)

	updateReq := dto.UpdateProductRequest{
		Name:  ptr("New Name"),
		Price: ptr(200.0),
	}

	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(&domains.Product{ID: 1}, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*domains.Product")).Return(nil)

	err := uc.Update(context.Background(), 1, updateReq)
	assert.NoError(t, err)
}

func ptr[T any](v T) *T {
	return &v
}
