import { useEffect, useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { api } from '../api'

export function ProductPage() {
  const { id } = useParams()
  const [p, setP] = useState<any>(null)
  const [currentUser, setCurrentUser] = useState<any>(null)
  const nav = useNavigate()

  useEffect(() => {
    api.product(id!).then(setP)
    api.me().then(setCurrentUser).catch(() => {})
  }, [id])

  const del = async () => {
    if (!confirm('Delete?')) return
    await api.deleteProduct(id!)
    nav('/')
  }

  if (!p) return <p>Loading...</p>

  const isOwner = currentUser?.id === p.seller_id

  return (
    <div className="card">
      <h1>{p.title}</h1>
      <p style={{ color: '#0066cc', fontSize: 24, fontWeight: 'bold' }}>${p.price}</p>
      <p style={{ color: '#888' }}>Category: {p.category?.name || '—'}</p>
      <p style={{ color: '#888' }}>Seller: {p.seller?.email}</p>
      <p style={{ marginTop: 16 }}>{p.description}</p>
      <div className="grid" style={{ marginTop: 16 }}>
        {p.images?.map((img: any) => <img key={img.id} src={img.url} className="product-img" />)}
      </div>
      {isOwner && (
        <div style={{ marginTop: 16 }}>
          <Link to={`/edit/${p.id}`} className="btn btn-primary" style={{ marginRight: 8 }}>Edit</Link>
          <button className="btn btn-danger" onClick={del}>Delete</button>
        </div>
      )}
    </div>
  )
}