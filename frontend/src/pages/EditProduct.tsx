import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { api } from '../api'

export function EditProduct() {
  const { id } = useParams()
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [price, setPrice] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [categories, setCategories] = useState<any[]>([])
  const [images, setImages] = useState<any[]>([])
  const nav = useNavigate()

  useEffect(() => {
    api.categories().then(setCategories)
    api.product(id!).then(p => {
      setTitle(p.title); setDescription(p.description); setPrice(p.price)
      setCategoryId(p.category_id || ''); setImages(p.images || [])
    })
  }, [id])

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    const data: any = { title, description, price: parseFloat(price) }
    if (categoryId) data.category_id = parseInt(categoryId)
    await api.updateProduct(id!, data)
    nav(`/product/${id}`)
  }

  const uploadImage = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    const img = await api.uploadImage(id!, file)
    setImages([...images, img])
  }

  const deleteImage = async (imgId: string) => {
    await api.deleteImage(id!, imgId)
    setImages(images.filter(i => i.id !== imgId))
  }

  return (
    <div className="card" style={{ maxWidth: 500, margin: '0 auto' }}>
      <h2>Edit Product</h2>
      <form onSubmit={submit}>
        <input value={title} onChange={e => setTitle(e.target.value)} required />
        <textarea value={description} onChange={e => setDescription(e.target.value)} rows={4} />
        <input type="number" step="0.01" value={price} onChange={e => setPrice(e.target.value)} required />
        <select value={categoryId} onChange={e => setCategoryId(e.target.value)}>
          <option value="">No category</option>
          {categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
        </select>
        <button className="btn btn-primary" type="submit">Save</button>
      </form>
      <h3 style={{ marginTop: 20 }}>Images</h3>
      <input type="file" accept="image/*" onChange={uploadImage} />
      <div className="grid">
        {images.map(img => (
          <div key={img.id} style={{ position: 'relative' }}>
            <img src={img.url} className="product-img" />
            <button className="btn btn-danger" style={{ position: 'absolute', top: 5, right: 5 }} onClick={() => deleteImage(img.id)}>×</button>
          </div>
        ))}
      </div>
    </div>
  )
}