# Backend E-commerce en Go + PostgreSQL

Este backend es una API REST sencilla y profesional para un E-commerce. Permite manejar productos, clientes y pedidos.

## Estructura del proyecto

```text
backend/
  cmd/api/main.go                 Punto de entrada del servidor
  internal/config/                Lee variables de entorno
  internal/database/              Conexion a PostgreSQL
  internal/model/                 Estructuras principales del negocio
  internal/repository/            Acceso a base de datos e interfaces
  internal/service/               Logica de negocio y validaciones
  internal/handler/               Endpoints HTTP y respuestas JSON
  internal/router/                Rutas y CORS
  migrations/schema.sql           Tablas de PostgreSQL
  migrations/seed.sql             Datos iniciales de prueba
  .env.example                    Variables de entorno de ejemplo
```

## Puntos importantes para explicar

- **Encapsulacion:** cada capa tiene una responsabilidad clara. El handler no accede directo a PostgreSQL; llama al servicio.
- **Interfaces:** los servicios dependen de interfaces como `ProductStore`, `CustomerStore` y `OrderStore`. Eso separa la logica del negocio de la base de datos.
- **Manejo de errores:** se usan errores propios como `ErrInvalidInput`, `ErrNotFound` y `ErrNoStock`, que luego se convierten en respuestas HTTP claras.
- **Comentarios:** la creacion de pedidos tiene comentarios porque es la parte mas delicada: calcula precios desde la base y usa transaccion para descontar stock.

## Preparar la base de datos

1. Crear la base de datos en PostgreSQL:

```sql
CREATE DATABASE ecommerce_go;
```

2. Ejecutar los scripts:

```bash
psql -U postgres -d ecommerce_go -f migrations/schema.sql
psql -U postgres -d ecommerce_go -f migrations/seed.sql
```

## Configurar variables

Copia `.env.example` como `.env` o define esas variables en tu terminal. Si usas los valores por defecto, el backend espera:

- Usuario: `postgres`
- Password: `postgres`
- Base de datos: `ecommerce_go`
- Puerto del servidor: `8080`

## Ejecutar

```bash
go mod tidy
go run ./cmd/api
```

## Endpoints

### Salud del servidor

`GET /api/health`

### Productos

`GET /api/products`

`GET /api/products/{id}`

`POST /api/products`

Ejemplo:

```json
{
  "name": "Mouse Pro",
  "description": "Mouse ergonomico para oficina",
  "price": 24.99,
  "stock": 15,
  "category": "Accesorios",
  "image_url": "https://example.com/mouse.jpg"
}
```

### Clientes

`GET /api/customers`

`GET /api/customers/{id}`

`POST /api/customers`

Ejemplo:

```json
{
  "name": "Luis Molina",
  "email": "luis@example.com",
  "phone": "0977777777",
  "address": "Av. Norte 100"
}
```

### Pedidos

`GET /api/orders`

`POST /api/orders`

Ejemplo:

```json
{
  "customer_id": 1,
  "items": [
    { "product_id": 1, "quantity": 1 },
    { "product_id": 2, "quantity": 2 }
  ]
}
```
