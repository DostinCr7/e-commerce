INSERT INTO products (name, description, price, stock, category, image_url) VALUES
('Laptop Nova 14', 'Laptop ligera para estudio y trabajo.', 899.99, 12, 'Tecnologia', 'https://images.unsplash.com/photo-1496181133206-80ce9b88a853'),
('Audifonos Pulse', 'Audifonos inalambricos con buena bateria.', 59.90, 30, 'Audio', 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e'),
('Mochila Urban', 'Mochila resistente para laptop y accesorios.', 39.50, 20, 'Accesorios', 'https://images.unsplash.com/photo-1553062407-98eeb64c6a62')
ON CONFLICT DO NOTHING;

INSERT INTO customers (name, email, phone, address) VALUES
('Ana Torres', 'ana@example.com', '0999999999', 'Av. Principal 123'),
('Carlos Ruiz', 'carlos@example.com', '0988888888', 'Calle Central 456')
ON CONFLICT (email) DO NOTHING;
