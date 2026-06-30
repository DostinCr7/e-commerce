package handler

import (
	"encoding/json"
	"net/http"

	"ecommerce-backend/internal/model"
	"ecommerce-backend/internal/service"
)

func (api *API) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, service.ErrInvalidInput)
		return
	}

	order, err := api.orders.Create(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func (api *API) ListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := api.orders.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, orders)
}
