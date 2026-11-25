import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'

export function MyProducts() {
  const [products, setProducts] = useState<any[]>([])

  useEffect(() => { 
    api.myProducts().then(setProducts).catch(console.error) 
  }, [])

  return (
    <div>
      <h1>Мои товары</h1>
      <div className="grid">
        {products.map(p => (
          <Link key={p.id} to={`/product/${p.id}`} style={{ textDecoration: 'none', color: 'inherit' }}>
            <div className="card">
              <h3>{p.title}</h3>
              <p style={{ color: '#0066cc', fontWeight: 'bold' }}>${p.price}</p>
            </div>
          </Link>
        ))}
      </div>
      {products.length === 0 && <p>У вас пока нет товаров. <Link to="/create">Создать первый!</Link></p>}
    </div>
  )
}