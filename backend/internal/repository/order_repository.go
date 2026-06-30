package repository

import (
	"context"
	"database/sql"
	"fmt"

	"ecommerce-backend/internal/model"
	"ecommerce-backend/internal/service"
)

type OrderRepository interface {
	Create(ctx context.Context, order model.Order) (model.Order, error)
	FindAll(ctx context.Context) ([]model.Order, error)
}

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) Create(ctx context.Context, order model.Order) (model.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Order{}, fmt.Errorf("iniciar transaccion: %w", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO orders (customer_id, status, total)
		VALUES ($1, $2, $3)
		RETURNING id, customer_id, status, total, created_at
	`, order.CustomerID, order.Status, order.Total).Scan(
		&order.ID,
		&order.CustomerID,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
	)
	if err != nil {
		return model.Order{}, fmt.Errorf("crear pedido: %w", err)
	}

	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = order.ID

		// El descuento de stock y el detalle del pedido viven en la misma transaccion.
		// Si no hay stock o falla el insert, PostgreSQL revierte todo con Rollback.
		result, err := tx.ExecContext(ctx, `
			UPDATE products
			SET stock = stock - $1
			WHERE id = $2 AND stock >= $1
		`, item.Quantity, item.ProductID)
		if err != nil {
			return model.Order{}, fmt.Errorf("descontar stock: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return model.Order{}, fmt.Errorf("verificar descuento de stock: %w", err)
		}
		if affected == 0 {
			return model.Order{}, service.ErrNoStock
		}

		err = tx.QueryRowContext(ctx, `
			INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price, subtotal)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`, item.OrderID, item.ProductID, item.Name, item.Quantity, item.UnitPrice, item.Subtotal).Scan(&item.ID)
		if err != nil {
			return model.Order{}, fmt.Errorf("crear detalle de pedido: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Order{}, fmt.Errorf("confirmar pedido: %w", err)
	}

	return order, nil
}

func (r *PostgresOrderRepository) FindAll(ctx context.Context) ([]model.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, customer_id, status, total, created_at
		FROM orders
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar pedidos: %w", err)
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	for rows.Next() {
		var order model.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.Status, &order.Total, &order.CreatedAt); err != nil {
			return nil, fmt.Errorf("leer pedido: %w", err)
		}
		items, err := r.findItemsByOrderID(ctx, order.ID)
		if err != nil {
			return nil, err
		}
		order.Items = items
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer pedidos: %w", err)
	}

	return orders, nil
}

func (r *PostgresOrderRepository) findItemsByOrderID(ctx context.Context, orderID int64) ([]model.OrderItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, order_id, product_id, product_name, quantity, unit_price, subtotal
		FROM order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("listar detalles del pedido: %w", err)
	}
	defer rows.Close()

	items := make([]model.OrderItem, 0)
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Subtotal); err != nil {
			return nil, fmt.Errorf("leer detalle del pedido: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
