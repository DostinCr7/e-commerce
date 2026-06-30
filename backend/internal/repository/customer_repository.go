package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ecommerce-backend/internal/model"
	"ecommerce-backend/internal/service"
)

type CustomerRepository interface {
	Create(ctx context.Context, customer model.CreateCustomerRequest) (model.Customer, error)
	FindAll(ctx context.Context) ([]model.Customer, error)
	FindByID(ctx context.Context, id int64) (model.Customer, error)
}

type PostgresCustomerRepository struct {
	db *sql.DB
}

func NewPostgresCustomerRepository(db *sql.DB) *PostgresCustomerRepository {
	return &PostgresCustomerRepository{db: db}
}

func (r *PostgresCustomerRepository) Create(ctx context.Context, customer model.CreateCustomerRequest) (model.Customer, error) {
	query := `
		INSERT INTO customers (name, email, phone, address)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE SET
			name = EXCLUDED.name,
			phone = EXCLUDED.phone,
			address = EXCLUDED.address
		RETURNING id, name, email, phone, address, created_at
	`

	var created model.Customer
	err := r.db.QueryRowContext(ctx, query,
		customer.Name,
		customer.Email,
		customer.Phone,
		customer.Address,
	).Scan(
		&created.ID,
		&created.Name,
		&created.Email,
		&created.Phone,
		&created.Address,
		&created.CreatedAt,
	)
	if err != nil {
		return model.Customer{}, fmt.Errorf("crear cliente: %w", err)
	}

	return created, nil
}

func (r *PostgresCustomerRepository) FindAll(ctx context.Context) ([]model.Customer, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, email, phone, address, created_at
		FROM customers
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}
	defer rows.Close()

	customers := make([]model.Customer, 0)
	for rows.Next() {
		var customer model.Customer
		if err := rows.Scan(&customer.ID, &customer.Name, &customer.Email, &customer.Phone, &customer.Address, &customer.CreatedAt); err != nil {
			return nil, fmt.Errorf("leer cliente: %w", err)
		}
		customers = append(customers, customer)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer clientes: %w", err)
	}

	return customers, nil
}

func (r *PostgresCustomerRepository) FindByID(ctx context.Context, id int64) (model.Customer, error) {
	var customer model.Customer
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, email, phone, address, created_at
		FROM customers
		WHERE id = $1
	`, id).Scan(&customer.ID, &customer.Name, &customer.Email, &customer.Phone, &customer.Address, &customer.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Customer{}, service.ErrNotFound
	}
	if err != nil {
		return model.Customer{}, fmt.Errorf("buscar cliente: %w", err)
	}

	return customer, nil
}
