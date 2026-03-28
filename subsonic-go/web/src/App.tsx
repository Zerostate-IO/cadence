import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from '@/features/auth/AuthContext'
import LoginPage from '@/features/auth/LoginPage'
import MainLayout from '@/components/layout/MainLayout'
import HomePage from '@/pages/HomePage'

/**
 * Protected route wrapper that redirects to login if not authenticated.
 */
function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return (
      <div className="loading-screen">
        <div className="loading-spinner" />
      </div>
    )
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  return <>{children}</>
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/"
        element={
          <ProtectedRoute>
            <MainLayout />
          </ProtectedRoute>
        }
      >
        <Route index element={<HomePage />} />
        <Route path="library/*" element={<div>Library (coming soon)</div>} />
        <Route path="search" element={<div>Search (coming soon)</div>} />
        <Route path="playlists" element={<div>Playlists (coming soon)</div>} />
        <Route path="settings" element={<div>Settings (coming soon)</div>} />
        <Route path="admin" element={<div>Admin (coming soon)</div>} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
