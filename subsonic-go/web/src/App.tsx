import { Routes, Route, Navigate, useLocation } from 'react-router-dom'
import { useAuth } from '@/features/auth/AuthContext'
import LoginPage from '@/features/auth/LoginPage'
import MainLayout from '@/components/layout/MainLayout'
import HomePage from '@/pages/HomePage'
import SearchPage from '@/pages/SearchPage'
import SettingsPage from '@/pages/SettingsPage'
import ArtistsPage from '@/pages/library/ArtistsPage'
import AlbumsPage from '@/pages/library/AlbumsPage'
import ArtistDetailPage from '@/pages/library/ArtistDetailPage'
import AlbumDetailPage from '@/pages/library/AlbumDetailPage'
import PlaylistsPage from '@/pages/PlaylistsPage'
import PlaylistDetailPage from '@/pages/PlaylistDetailPage'
import StarredPage from '@/pages/StarredPage'
import SharesPage from '@/pages/SharesPage'
import BookmarksPage from '@/pages/BookmarksPage'
import PodcastsPage from '@/pages/PodcastsPage'
import RadioPage from '@/pages/RadioPage'
import RequestsPage from '@/pages/RequestsPage'
import AdminUsersPage from '@/pages/admin/AdminUsersPage'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) {
    return (
      <div className="loading-screen">
        <div className="loading-spinner" />
      </div>
    )
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: location }} replace />
  }

  return <>{children}</>
}

function AdminRoute({ children }: { children: React.ReactNode }) {
  const { user, isAuthenticated, isLoading } = useAuth()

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

  const isAdmin = user?.roles?.includes('admin') ?? false
  if (!isAdmin) {
    return <Navigate to="/" replace />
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
        <Route path="search" element={<SearchPage />} />
        <Route path="settings" element={<SettingsPage />} />
        <Route path="library" element={<Navigate to="/library/artists" replace />} />
        <Route path="library/artists" element={<ArtistsPage />} />
        <Route path="library/artist/:id" element={<ArtistDetailPage />} />
        <Route path="library/albums" element={<AlbumsPage />} />
        <Route path="library/album/:id" element={<AlbumDetailPage />} />
        <Route path="playlists" element={<PlaylistsPage />} />
        <Route path="playlists/:id" element={<PlaylistDetailPage />} />
        <Route path="starred" element={<StarredPage />} />
        <Route path="shares" element={<SharesPage />} />
        <Route path="bookmarks" element={<BookmarksPage />} />
        <Route path="podcasts" element={<PodcastsPage />} />
        <Route path="radio" element={<RadioPage />} />
        <Route path="requests" element={<RequestsPage />} />
        <Route path="admin" element={<Navigate to="/admin/users" replace />} />
        <Route
          path="admin/users"
          element={
            <AdminRoute>
              <AdminUsersPage />
            </AdminRoute>
          }
        />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
