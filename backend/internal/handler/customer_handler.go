package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecommerce-backend/internal/model"
	"ecommerce-backend/internal/service"
)

func (api *API) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var req model.CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, service.ErrInvalidInput)
		return
	}

	customer, err := api.customers.Create(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, customer)
}

func (api *API) ListCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := api.customers.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, customers)
}

func (api *API) GetCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, service.ErrInvalidInput)
		return
	}

	customer, err := api.customers.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, customer)
}
