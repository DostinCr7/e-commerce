package service

import (
	"context"
	"strings"

	"ecommerce-backend/internal/model"
)

type ProductStore interface {
	Create(ctx context.Context, product model.CreateProductRequest) (model.Product, error)
	FindAll(ctx context.Context) ([]model.Product, error)
	FindByID(ctx context.Context, id int64) (model.Product, error)
	DecreaseStock(ctx context.Context, productID int64, quantity int) error
}

type ProductService struct {
	store ProductStore
}

func NewProductService(store ProductStore) *ProductService {
	return &ProductService{store: store}
}

func (s *ProductService) Create(ctx context.Context, req model.CreateProductRequest) (model.Product, error) {
	if strings.TrimSpace(req.Name) == "" || req.Price <= 0 || req.Stock < 0 {
		return model.Product{}, ErrInvalidInput
	}

	return s.store.Create(ctx, req)
}

func (s *ProductService) List(ctx context.Context) ([]model.Product, error) {
	return s.store.FindAll(ctx)
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (model.Product, error) {
	if id <= 0 {
		return model.Product{}, ErrInvalidInput
	}
	return s.store.FindByID(ctx, id)
}
