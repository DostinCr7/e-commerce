import { Minus, Plus, ShoppingCart, Trash2 } from 'lucide-react'

export default function CartPanel({ items, total, onIncrease, onDecrease, onRemove, onSubmitOrder, form, onFormChange, submitting }) {
  return (
    <aside className="cart-panel">
      <div className="panel-title">
        <ShoppingCart size={20} />
        <h2>Carrito</h2>
      </div>

      <div className="cart-items">
        {items.length === 0 ? (
          <p className="empty-text">Agrega productos para crear un pedido.</p>
        ) : (
          items.map((item) => (
            <div className="cart-item" key={item.id}>
              <div>
                <strong>{item.name}</strong>
                <span>{'$'}{Number(item.price).toFixed(2)} x {item.quantity}</span>
              </div>
              <div className="quantity-controls">
                <button type="button" title="Disminuir" onClick={() => onDecrease(item.id)}>
                  <Minus size={15} />
                </button>
                <span>{item.quantity}</span>
                <button type="button" title="Aumentar" onClick={() => onIncrease(item.id)}>
                  <Plus size={15} />
                </button>
                <button type="button" title="Eliminar" onClick={() => onRemove(item.id)}>
                  <Trash2 size={15} />
                </button>
              </div>
            </div>
          ))
        )}
      </div>

      <div className="total-row">
        <span>Total</span>
        <strong>{'$'}{total.toFixed(2)}</strong>
      </div>

      <form className="checkout-form" onSubmit={onSubmitOrder}>
        <label>
          Nombre
          <input name="name" value={form.name} onChange={onFormChange} placeholder="Ej. Ana Torres" required />
        </label>
        <label>
          Email
          <input name="email" type="email" value={form.email} onChange={onFormChange} placeholder="ana@email.com" required />
        </label>
        <label>
          Telefono
          <input name="phone" value={form.phone} onChange={onFormChange} placeholder="0999999999" />
        </label>
        <label>
          Direccion
          <textarea name="address" value={form.address} onChange={onFormChange} placeholder="Direccion de entrega" />
        </label>
        <button className="primary-button checkout-button" disabled={items.length === 0 || submitting}>
          {submitting ? 'Procesando...' : 'Crear pedido'}
        </button>
      </form>
    </aside>
  )
}
