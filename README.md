# E-commerce Go + PostgreSQL + React

Proyecto académico de un E-commerce desarrollado con **Go**, **PostgreSQL** y **React + Vite**.

## Descripción

El sistema permite listar productos, agregarlos a un carrito, registrar clientes y crear pedidos. El backend valida la información, calcula el total y actualiza el stock en PostgreSQL.

## Tecnologías

- Go
- PostgreSQL
- React + Vite
- API REST
- HTML / CSS / JavaScript

## Funcionalidades

- Catálogo de productos
- Carrito de compras
- Registro de cliente
- Creación de pedidos
- Actualización de stock
- Manejo de errores
- Interfaces y encapsulamiento en Go

## Estructura

```text
backend/    API en Go y conexión PostgreSQL
frontend/   Interfaz en React
outputs/    Presentación e informe
Base de datos
Crear la base:
CREATE DATABASE ecommerce_go;
Ejecutar migraciones desde backend:
psql -U postgres -d ecommerce_go -f migrations/schema.sql
psql -U postgres -d ecommerce_go -f migrations/seed.sql
Ejecutar backend
cd backend
go mod tidy
go run ./cmd/api
Backend:
http://localhost:8080
Ejecutar frontend
cd frontend
npm install
npm run dev
Frontend:
http://localhost:5173
Conceptos aplicados
Encapsulamiento: separación por capas y atributos internos como store y db.
Interfaces: uso de ProductStore, CustomerStore y OrderStore.
Manejo de errores: validación de datos, recursos inexistentes y stock insuficiente.
Comentarios: explicación de funcionalidades importantes como la creación de pedidos.
Autor
Joel Cruz
