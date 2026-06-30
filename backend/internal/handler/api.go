package handler

import "ecommerce-backend/internal/service"

type API struct {
	products  *service.ProductService
	customers *service.CustomerService
	orders    *service.OrderService
}

func NewAPI(products *service.ProductService, customers *service.CustomerService, orders *service.OrderService) *API {
	return &API{products: products, customers: customers, orders: orders}
}
