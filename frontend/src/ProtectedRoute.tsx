import { Navigate } from 'react-router-dom'

export function ProtectedRoute({ children }: { children: JSX.Element }) {
  if (!localStorage.getItem('token')) {
    return <Navigate to="/login" replace />
  }
  return children
}