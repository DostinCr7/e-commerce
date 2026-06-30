package main

import (
	"database/sql"
	"log"
	"net/http"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/handler"
	"ecommerce-backend/internal/repository"
	"ecommerce-backend/internal/router"
	"ecommerce-backend/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("error conectando a PostgreSQL: %v", err)
	}
	defer closeDB(db)

	productRepo := repository.NewPostgresProductRepository(db)
	customerRepo := repository.NewPostgresCustomerRepository(db)
	orderRepo := repository.NewPostgresOrderRepository(db)

	productService := service.NewProductService(productRepo)
	customerService := service.NewCustomerService(customerRepo)
	orderService := service.NewOrderService(orderRepo, productRepo, customerRepo)

	api := handler.NewAPI(productService, customerService, orderService)
	mux := router.New(api)

	log.Printf("Servidor escuchando en http://localhost:%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatalf("error iniciando servidor: %v", err)
	}
}

func closeDB(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Printf("error cerrando conexion de base de datos: %v", err)
	}
}
