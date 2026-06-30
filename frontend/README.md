# Frontend E-commerce con React + Vite

Este frontend consume el backend en Go desde `http://localhost:8080/api`.

## Estructura

```text
frontend/
  index.html
  package.json
  public/
    placeholder-product.svg
  src/
    main.jsx                     Arranque de React
    App.jsx                      Pantalla principal y estado del carrito
    services/api.js              Funciones para consumir el backend
    components/Header.jsx        Encabezado
    components/ProductGrid.jsx   Catalogo de productos
    components/CartPanel.jsx     Carrito y formulario de pedido
    styles.css                   Estilos de la interfaz
```

## Como ejecutarlo

1. Primero deja corriendo el backend:

```powershell
cd "C:\Users\Joel Cruz\Documents\Codex\2026-06-28\necesito-hacer-un-proyecto-no-muy\backend"
go run ./cmd/api
```

2. En otra terminal entra al frontend:

```powershell
cd "C:\Users\Joel Cruz\Documents\Codex\2026-06-28\necesito-hacer-un-proyecto-no-muy\frontend"
npm install
npm run dev
```

3. Abre la URL que muestre Vite, normalmente:

```text
http://localhost:5173
```

## Que hace

- Lista productos desde PostgreSQL usando el backend.
- Permite agregar productos al carrito.
- Crea un cliente desde el formulario.
- Crea un pedido con los productos del carrito.
- Actualiza el stock cuando el pedido se registra.

## Si tu backend usa otro puerto

Crea un archivo `.env` dentro de `frontend` y coloca:

```text
VITE_API_URL=http://localhost:8080/api
```

Cambia el puerto si tu backend no usa `8080`.
