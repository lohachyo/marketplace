import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'

export function CreateProduct() {
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [price, setPrice] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [categories, setCategories] = useState<any[]>([])
  const [err, setErr] = useState('')
  const nav = useNavigate()

  useEffect(() => { api.categories().then(setCategories) }, [])

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      const data: any = { title, description, price: parseFloat(price) }
      if (categoryId) data.category_id = parseInt(categoryId)
      const p = await api.createProduct(data)
      nav(`/product/${p.id}`)
    } catch (e: any) { setErr(e.message) }
  }

  return (
    <div className="card" style={{ maxWidth: 500, margin: '0 auto' }}>
      <h2>Create Product</h2>
      {err && <p style={{ color: 'red' }}>{err}</p>}
      <form onSubmit={submit}>
        <input placeholder="Title" value={title} onChange={e => setTitle(e.target.value)} required />
        <textarea placeholder="Description" value={description} onChange={e => setDescription(e.target.value)} rows={4} />
        <input type="number" step="0.01" placeholder="Price" value={price} onChange={e => setPrice(e.target.value)} required />
        <select value={categoryId} onChange={e => setCategoryId(e.target.value)}>
          <option value="">No category</option>
          {categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
        </select>
        <button className="btn btn-primary" type="submit">Create</button>
      </form>
    </div>
  )
}