import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'

export function Catalog() {
  const [products, setProducts] = useState<any[]>([])
  const [categories, setCategories] = useState<any[]>([])
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('')
  const [minPrice, setMinPrice] = useState('')
  const [maxPrice, setMaxPrice] = useState('')
  const [sort, setSort] = useState('date_desc')
  const [page, setPage] = useState(0)
  const [total, setTotal] = useState(0)
  const limit = 12

  useEffect(() => {
    api.categories().then(setCategories)
  }, [])

  useEffect(() => {
    const params: Record<string, string> = {
      limit: String(limit), offset: String(page * limit), sort,
    }
    if (search) params.search = search
    if (category) params.category_id = category
    if (minPrice) params.min_price = minPrice
    if (maxPrice) params.max_price = maxPrice
    api.products(params).then(r => { setProducts(r.data || []); setTotal(r.total) })
  }, [search, category, minPrice, maxPrice, sort, page])

  return (
    <div>
      <h1>Catalog</h1>
      <div className="filters">
        <input placeholder="Search..." value={search} onChange={e => { setSearch(e.target.value); setPage(0) }} />
        <select value={category} onChange={e => { setCategory(e.target.value); setPage(0) }}>
          <option value="">All categories</option>
          {categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
        </select>
        <input type="number" placeholder="Min price" value={minPrice} onChange={e => { setMinPrice(e.target.value); setPage(0) }} />
        <input type="number" placeholder="Max price" value={maxPrice} onChange={e => { setMaxPrice(e.target.value); setPage(0) }} />
        <select value={sort} onChange={e => setSort(e.target.value)}>
          <option value="date_desc">Newest</option>
          <option value="date_asc">Oldest</option>
          <option value="price_asc">Price ↑</option>
          <option value="price_desc">Price ↓</option>
        </select>
      </div>
      <p>Total: {total}</p>
      <div className="grid">
        {products.map(p => (
          <Link key={p.id} to={`/product/${p.id}`} style={{ textDecoration: 'none', color: 'inherit' }}>
            <div className="card">
              {p.images?.[0] && <img src={p.images[0].url} className="product-img" />}
              <h3>{p.title}</h3>
              <p style={{ color: '#0066cc', fontWeight: 'bold' }}>${p.price}</p>
              <p style={{ fontSize: 12, color: '#888' }}>{p.category?.name}</p>
            </div>
          </Link>
        ))}
      </div>
      <div style={{ marginTop: 20, textAlign: 'center' }}>
        <button className="btn" disabled={page === 0} onClick={() => setPage(p => p - 1)}>Prev</button>
        <span style={{ margin: '0 10px' }}>Page {page + 1}</span>
        <button className="btn" disabled={(page + 1) * limit >= total} onClick={() => setPage(p => p + 1)}>Next</button>
      </div>
    </div>
  )
}