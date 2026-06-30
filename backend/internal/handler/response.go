package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"ecommerce-backend/internal/service"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "error generando respuesta", http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "error interno del servidor"

	switch {
	case errors.Is(err, service.ErrInvalidInput):
		status = http.StatusBadRequest
		message = "los datos enviados no son validos"
	case errors.Is(err, service.ErrNotFound):
		status = http.StatusNotFound
		message = "recurso no encontrado"
	case errors.Is(err, service.ErrNoStock):
		status = http.StatusConflict
		message = "stock insuficiente para completar el pedido"
	}

	writeJSON(w, status, errorResponse{Error: message})
}
