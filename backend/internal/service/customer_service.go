package service

import (
	"context"
	"strings"

	"ecommerce-backend/internal/model"
)

type CustomerStore interface {
	Create(ctx context.Context, customer model.CreateCustomerRequest) (model.Customer, error)
	FindAll(ctx context.Context) ([]model.Customer, error)
	FindByID(ctx context.Context, id int64) (model.Customer, error)
}

type CustomerService struct {
	store CustomerStore
}

func NewCustomerService(store CustomerStore) *CustomerService {
	return &CustomerService{store: store}
}

func (s *CustomerService) Create(ctx context.Context, req model.CreateCustomerRequest) (model.Customer, error) {
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		return model.Customer{}, ErrInvalidInput
	}

	return s.store.Create(ctx, req)
}

func (s *CustomerService) List(ctx context.Context) ([]model.Customer, error) {
	return s.store.FindAll(ctx)
}

func (s *CustomerService) GetByID(ctx context.Context, id int64) (model.Customer, error) {
	if id <= 0 {
		return model.Customer{}, ErrInvalidInput
	}
	return s.store.FindByID(ctx, id)
}
