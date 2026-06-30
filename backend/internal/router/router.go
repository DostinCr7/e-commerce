package router

import (
	"net/http"

	"ecommerce-backend/internal/handler"
)

func New(api *handler.API) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("GET /api/products", api.ListProducts)
	mux.HandleFunc("POST /api/products", api.CreateProduct)
	mux.HandleFunc("GET /api/products/{id}", api.GetProduct)

	mux.HandleFunc("GET /api/customers", api.ListCustomers)
	mux.HandleFunc("POST /api/customers", api.CreateCustomer)
	mux.HandleFunc("GET /api/customers/{id}", api.GetCustomer)

	mux.HandleFunc("GET /api/orders", api.ListOrders)
	mux.HandleFunc("POST /api/orders", api.CreateOrder)

	return cors(mux)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
