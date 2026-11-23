import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'

export function Register({ onRegister }: { onRegister: (u: any) => void }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [err, setErr] = useState('')
  const nav = useNavigate()

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      const r = await api.register(email, password)
      localStorage.setItem('token', r.access_token)
      const me = await api.me()
      onRegister(me)
      nav('/')
    } catch (e: any) { setErr(e.message) }
  }

  return (
    <div className="card" style={{ maxWidth: 400, margin: '40px auto' }}>
      <h2>Register</h2>
      {err && <p style={{ color: 'red' }}>{err}</p>}
      <form onSubmit={submit}>
        <input placeholder="Email" value={email} onChange={e => setEmail(e.target.value)} />
        <input type="password" placeholder="Password (min 6 chars)" value={password} onChange={e => setPassword(e.target.value)} />
        <button className="btn btn-primary" type="submit">Register</button>
      </form>
    </div>
  )
}