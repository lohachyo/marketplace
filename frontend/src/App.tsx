import { Routes, Route, Link, useNavigate } from 'react-router-dom'
import { useState, useEffect } from 'react'
import { Catalog } from './pages/Catalog'
import { ProductPage } from './pages/ProductPage'
import { CreateProduct } from './pages/CreateProduct'
import { EditProduct } from './pages/EditProduct'
import { Login } from './pages/Login'
import { Register } from './pages/Register'
import { MyProducts } from './pages/MyProducts'
import { api } from './api'

export default function App() {
  const [user, setUser] = useState<{ id: string; email: string } | null>(null)
  const navigate = useNavigate()

  useEffect(() => {
    if (localStorage.getItem('token')) {
      api.me().then(setUser).catch(() => localStorage.removeItem('token'))
    }
  }, [])

  const logout = () => {
    localStorage.removeItem('token')
    setUser(null)
    navigate('/login')
  }

  return (
    <>
      <nav className="nav">
        <div>
          <Link to="/"><strong>Marketplace</strong></Link>
          <Link to="/">Catalog</Link>
          {user && <Link to="/my">My Products</Link>}
          {user && <Link to="/create">+ New</Link>}
        </div>
        <div>
          {user ? (
            <>
              <span>{user.email}</span>
              <button className="btn" onClick={logout}>Logout</button>
            </>
          ) : (
            <>
              <Link to="/login">Login</Link>
              <Link to="/register">Register</Link>
            </>
          )}
        </div>
      </nav>
      <div className="container">
        <Routes>
          <Route path="/" element={<Catalog />} />
          <Route path="/product/:id" element={<ProductPage />} />
          <Route path="/create" element={<CreateProduct />} />
          <Route path="/edit/:id" element={<EditProduct />} />
          <Route path="/login" element={<Login onLogin={(u) => setUser(u)} />} />
          <Route path="/register" element={<Register onRegister={(u) => setUser(u)} />} />
          <Route path="/my" element={<MyProducts />} />
        </Routes>
      </div>
    </>
  )
}