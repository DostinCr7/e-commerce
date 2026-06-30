import { Plus, RefreshCcw } from 'lucide-react'

export default function ProductGrid({ products, loading, error, onAddToCart, onRetry }) {
  if (loading) {
    return <div className="state-panel">Cargando productos...</div>
  }

  if (error) {
    return (
      <div className="state-panel error-panel">
        <p>{error}</p>
        <button className="secondary-button" onClick={onRetry}>
          <RefreshCcw size={16} />
          Reintentar
        </button>
      </div>
    )
  }

  return (
    <section className="product-grid" aria-label="Catalogo de productos">
      {products.map((product) => (
        <article className="product-card" key={product.id}>
          <div className="product-image-wrap">
            <img src={product.image_url || '/placeholder-product.svg'} alt={product.name} />
            <span className="category-tag">{product.category}</span>
          </div>
          <div className="product-content">
            <div>
              <h2>{product.name}</h2>
              <p>{product.description}</p>
            </div>
            <div className="product-meta">
              <strong>{'$'}{Number(product.price).toFixed(2)}</strong>
              <span>Stock: {product.stock}</span>
            </div>
            <button className="primary-button" disabled={product.stock <= 0} onClick={() => onAddToCart(product)}>
              <Plus size={17} />
              Agregar
            </button>
          </div>
        </article>
      ))}
    </section>
  )
}
