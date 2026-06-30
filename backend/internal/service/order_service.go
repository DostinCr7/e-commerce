package service

import (
	"context"

	"ecommerce-backend/internal/model"
)

type OrderStore interface {
	Create(ctx context.Context, order model.Order) (model.Order, error)
	FindAll(ctx context.Context) ([]model.Order, error)
}

type OrderService struct {
	orders    OrderStore
	products  ProductStore
	customers CustomerStore
}

func NewOrderService(orders OrderStore, products ProductStore, customers CustomerStore) *OrderService {
	return &OrderService{orders: orders, products: products, customers: customers}
}

func (s *OrderService) Create(ctx context.Context, req model.CreateOrderRequest) (model.Order, error) {
	if req.CustomerID <= 0 || len(req.Items) == 0 {
		return model.Order{}, ErrInvalidInput
	}

	if _, err := s.customers.FindByID(ctx, req.CustomerID); err != nil {
		return model.Order{}, err
	}

	order := model.Order{CustomerID: req.CustomerID, Status: "PENDIENTE"}

	// La orden se calcula desde los productos reales de la base de datos.
	// Asi evitamos confiar en precios enviados por el cliente desde el frontend.
	for _, requestedItem := range req.Items {
		if requestedItem.ProductID <= 0 || requestedItem.Quantity <= 0 {
			return model.Order{}, ErrInvalidInput
		}

		product, err := s.products.FindByID(ctx, requestedItem.ProductID)
		if err != nil {
			return model.Order{}, err
		}
		if product.Stock < requestedItem.Quantity {
			return model.Order{}, ErrNoStock
		}

		subtotal := product.Price * float64(requestedItem.Quantity)
		order.Total += subtotal
		order.Items = append(order.Items, model.OrderItem{
			ProductID: product.ID,
			Name:      product.Name,
			Quantity:  requestedItem.Quantity,
			UnitPrice: product.Price,
			Subtotal:  subtotal,
		})
	}

	return s.orders.Create(ctx, order)
}

func (s *OrderService) List(ctx context.Context) ([]model.Order, error) {
	return s.orders.FindAll(ctx)
}
