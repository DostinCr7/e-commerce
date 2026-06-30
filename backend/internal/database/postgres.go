package database

import (
	"database/sql"
	"fmt"
	"time"

	"ecommerce-backend/internal/config"

	_ "github.com/lib/pq"
)

func Open(cfg config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL())
	if err != nil {
		return nil, fmt.Errorf("preparar conexion: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("verificar conexion: %w", err)
	}

	return db, nil
}
