import { ShoppingBag, ShoppingCart } from 'lucide-react'

export default function Header({ cartCount }) {
  return (
    <header className="app-header">
      <div className="brand">
        <div className="brand-icon">
          <ShoppingBag size={24} />
        </div>
        <div>
          <p className="eyebrow">E-commerce Go</p>
          <h1>NovaShop</h1>
        </div>
      </div>

      <div className="cart-pill" title="Productos en el carrito">
        <ShoppingCart size={19} />
        <span>{cartCount}</span>
      </div>
    </header>
  )
}
