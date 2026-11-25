import { Routes, Route, Link, useNavigate } from 'react-router-dom'
import { useState, useEffect } from 'react'
import { api } from './api'

import { Catalog } from './pages/Catalog'
import { ProductPage } from './pages/ProductPage'
import { CreateProduct } from './pages/CreateProduct'
import { EditProduct } from './pages/EditProduct'
import { Login } from './pages/Login'
import { Register } from './pages/Register'
import { MyProducts } from './pages/MyProducts'
import { ProtectedRoute } from './ProtectedRoute' // <-- Добавлен импорт защиты

export default function App() {
  const [user, setUser] = useState<{ id: string; email: string } | null>(null)
  const navigate = useNavigate()

  // При загрузке страницы проверяем, есть ли токен, и если да — загружаем данные пользователя
  useEffect(() => {
    if (localStorage.getItem('token')) {
      api.me()
        .then(setUser)
        .catch(() => {
          // Если токен протух или невалиден, очищаем его
          localStorage.removeItem('token')
        })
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
              <span style={{ marginRight: '10px', color: '#666' }}>{user.email}</span>
              <button className="btn btn-danger" onClick={logout}>Logout</button>
            </>
          ) : (
            <>
              <Link to="/login" style={{ marginRight: '10px' }}>Login</Link>
              <Link to="/register">Register</Link>
            </>
          )}
        </div>
      </nav>

      <div className="container">
        <Routes>
          {/* Публичные страницы */}
          <Route path="/" element={<Catalog />} />
          <Route path="/product/:id" element={<ProductPage />} />
          
          {/* Страницы авторизации (после успеха перекидываем на главную) */}
          <Route 
            path="/login" 
            element={<Login onLogin={(u) => { setUser(u); navigate('/') }} />} 
          />
          <Route 
            path="/register" 
            element={<Register onRegister={(u) => { setUser(u); navigate('/') }} />} 
          />

          {/* 🔒 ЗАЩИЩЕННЫЕ страницы: без токена редирект на /login */}
          <Route 
            path="/create" 
            element={<ProtectedRoute><CreateProduct /></ProtectedRoute>} 
          />
          <Route 
            path="/edit/:id" 
            element={<ProtectedRoute><EditProduct /></ProtectedRoute>} 
          />
          <Route 
            path="/my" 
            element={<ProtectedRoute><MyProducts /></ProtectedRoute>} 
          />
        </Routes>
      </div>
    </>
  )
}