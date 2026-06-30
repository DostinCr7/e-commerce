package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ecommerce-backend/internal/model"
	"ecommerce-backend/internal/service"
)

type ProductRepository interface {
	Create(ctx context.Context, product model.CreateProductRequest) (model.Product, error)
	FindAll(ctx context.Context) ([]model.Product, error)
	FindByID(ctx context.Context, id int64) (model.Product, error)
	DecreaseStock(ctx context.Context, productID int64, quantity int) error
}

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

func (r *PostgresProductRepository) Create(ctx context.Context, product model.CreateProductRequest) (model.Product, error) {
	query := `
		INSERT INTO products (name, description, price, stock, category, image_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, description, price, stock, category, image_url, created_at
	`

	var created model.Product
	err := r.db.QueryRowContext(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.ImageURL,
	).Scan(
		&created.ID,
		&created.Name,
		&created.Description,
		&created.Price,
		&created.Stock,
		&created.Category,
		&created.ImageURL,
		&created.CreatedAt,
	)
	if err != nil {
		return model.Product{}, fmt.Errorf("crear producto: %w", err)
	}

	return created, nil
}

func (r *PostgresProductRepository) FindAll(ctx context.Context) ([]model.Product, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, price, stock, category, image_url, created_at
		FROM products
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar productos: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var product model.Product
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.Category,
			&product.ImageURL,
			&product.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("leer producto: %w", err)
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer productos: %w", err)
	}

	return products, nil
}

func (r *PostgresProductRepository) FindByID(ctx context.Context, id int64) (model.Product, error) {
	query := `
		SELECT id, name, description, price, stock, category, image_url, created_at
		FROM products
		WHERE id = $1
	`

	var product model.Product
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.Category,
		&product.ImageURL,
		&product.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, service.ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("buscar producto: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) DecreaseStock(ctx context.Context, productID int64, quantity int) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE products
		SET stock = stock - $1
		WHERE id = $2 AND stock >= $1
	`, quantity, productID)
	if err != nil {
		return fmt.Errorf("descontar stock: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar stock descontado: %w", err)
	}
	if affected == 0 {
		return service.ErrNoStock
	}

	return nil
}
