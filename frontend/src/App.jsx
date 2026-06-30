import { useEffect, useMemo, useState } from 'react'
import Header from './components/Header.jsx'
import ProductGrid from './components/ProductGrid.jsx'
import CartPanel from './components/CartPanel.jsx'
import { createCustomer, createOrder, getProducts } from './services/api.js'

const initialForm = {
  name: '',
  email: '',
  phone: '',
  address: '',
}

export default function App() {
  const [products, setProducts] = useState([])
  const [cart, setCart] = useState([])
  const [form, setForm] = useState(initialForm)
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const cartCount = cart.reduce((sum, item) => sum + item.quantity, 0)
  const total = useMemo(() => cart.reduce((sum, item) => sum + Number(item.price) * item.quantity, 0), [cart])

  async function loadProducts() {
    try {
      setLoading(true)
      setError('')
      const data = await getProducts()
      setProducts(data)
    } catch (err) {
      setError('No se pudo conectar con el backend. Verifica que Go este corriendo en el puerto 8080.')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadProducts()
  }, [])

  function addToCart(product) {
    setNotice('')
    setCart((current) => {
      const existing = current.find((item) => item.id === product.id)
      if (existing) {
        return current.map((item) => item.id === product.id ? { ...item, quantity: Math.min(item.quantity + 1, product.stock) } : item)
      }
      return [...current, { ...product, quantity: 1 }]
    })
  }

  function increaseQuantity(productID) {
    setCart((current) => current.map((item) => item.id === productID ? { ...item, quantity: Math.min(item.quantity + 1, item.stock) } : item))
  }

  function decreaseQuantity(productID) {
    setCart((current) => current
      .map((item) => item.id === productID ? { ...item, quantity: item.quantity - 1 } : item)
      .filter((item) => item.quantity > 0))
  }

  function removeItem(productID) {
    setCart((current) => current.filter((item) => item.id !== productID))
  }

  function handleFormChange(event) {
    const { name, value } = event.target
    setForm((current) => ({ ...current, [name]: value }))
  }

  async function handleSubmitOrder(event) {
    event.preventDefault()

    try {
      setSubmitting(true)
      setNotice('')
      setError('')

      const customer = await createCustomer(form)
      await createOrder({
        customer_id: customer.id,
        items: cart.map((item) => ({ product_id: item.id, quantity: item.quantity })),
      })

      setCart([])
      setForm(initialForm)
      setNotice('Pedido creado correctamente. El stock fue actualizado en PostgreSQL.')
      await loadProducts()
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="app-shell">
      <Header cartCount={cartCount} />

      <main className="main-layout">
        <section className="catalog-section">
          <div className="section-heading">
            <div>
              <p className="eyebrow">Catalogo</p>
              <h2>Productos disponibles</h2>
            </div>
            {notice && <p className="notice success">{notice}</p>}
          </div>

          <ProductGrid products={products} loading={loading} error={error} onAddToCart={addToCart} onRetry={loadProducts} />
        </section>

        <CartPanel
          items={cart}
          total={total}
          form={form}
          submitting={submitting}
          onFormChange={handleFormChange}
          onSubmitOrder={handleSubmitOrder}
          onIncrease={increaseQuantity}
          onDecrease={decreaseQuantity}
          onRemove={removeItem}
        />
      </main>
    </div>
  )
}
