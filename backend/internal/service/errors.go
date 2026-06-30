package service

import "errors"

var (
	ErrInvalidInput = errors.New("datos invalidos")
	ErrNotFound     = errors.New("recurso no encontrado")
	ErrNoStock      = errors.New("stock insuficiente")
)
