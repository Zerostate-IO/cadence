import { useState } from 'react'
import { Outlet, NavLink } from 'react-router-dom'
import { useAuth } from '@/features/auth/AuthContext'
import LyricsModal from '@/components/LyricsModal/LyricsModal'
import styles from './MainLayout.module.css'

export default function MainLayout() {
  const { user, logout } = useAuth()
  const [showLyrics, setShowLyrics] = useState(false)

  const handleLogout = () => {
    logout()
  }

  const handleOpenLyrics = () => {
    setShowLyrics(true)
  }

  const handleCloseLyrics = () => {
    setShowLyrics(false)
  }

  return (
    <div className={styles.layout}>
      <aside className={styles.sidebar}>
        <div className={styles.logo}>
          <svg viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg">
            <rect width="32" height="32" rx="6" fill="var(--color-primary-500)"/>
            <path d="M16 6c5.523 0 10 4.477 10 10s-4.477 10-10 10S6 21.523 6 16 10.477 6 16 6z" stroke="#fff" strokeWidth="2" fill="none"/>
            <circle cx="16" cy="16" r="3" fill="#fff"/>
            <path d="M16 10v-4M16 26v-4M10 16H6M26 16h-4" stroke="#fff" strokeWidth="2" strokeLinecap="round"/>
          </svg>
          <span className={styles.logoText}>Subsonic</span>
        </div>

        <nav className={styles.nav}>
          <NavLink to="/" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`} end>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M3 9l9-7 9 7v11a2 2 0 01-2 2H5a2 2 0 01-2-2z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
              <path d="M9 22V12h6v10" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            <span className={styles.navText}>Home</span>
          </NavLink>

          <NavLink to="/library/artists" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="12" cy="8" r="4" stroke="currentColor" strokeWidth="2"/>
              <path d="M4 20c0-4 4-6 8-6s8 2 8 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Artists</span>
          </NavLink>

          <NavLink to="/library/albums" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" strokeWidth="2"/>
              <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
            </svg>
            <span className={styles.navText}>Albums</span>
          </NavLink>

          <NavLink to="/playlists" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Playlists</span>
          </NavLink>

          <NavLink to="/starred" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z" stroke="currentColor" strokeWidth="2" strokeLinejoin="round"/>
            </svg>
            <span className={styles.navText}>Starred</span>
          </NavLink>

          <NavLink to="/shares" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="18" cy="5" r="3" stroke="currentColor" strokeWidth="2"/>
              <circle cx="6" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
              <circle cx="18" cy="19" r="3" stroke="currentColor" strokeWidth="2"/>
              <path d="M8.59 13.51l6.83 3.98M15.41 6.51l-6.82 3.98" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Shares</span>
          </NavLink>

          <NavLink to="/bookmarks" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M19 21l-7-5-7 5V5a2 2 0 012-2h10a2 2 0 012 2z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            <span className={styles.navText}>Bookmarks</span>
          </NavLink>

          <NavLink to="/podcasts" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="12" cy="12" r="2" stroke="currentColor" strokeWidth="2"/>
              <path d="M12 2a10 10 0 0110 10M12 2a10 10 0 00-10 10M12 6a6 6 0 016 6M12 6a6 6 0 00-6 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Podcasts</span>
          </NavLink>

          <NavLink to="/radio" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <rect x="2" y="7" width="20" height="14" rx="2" stroke="currentColor" strokeWidth="2"/>
              <circle cx="8" cy="14" r="2" stroke="currentColor" strokeWidth="2"/>
              <path d="M16 11h2M16 15h2" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Radio</span>
          </NavLink>

          <NavLink to="/requests" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M12 5v14M5 12h14" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
              <circle cx="12" cy="12" r="9" stroke="currentColor" strokeWidth="2" strokeDasharray="4 3"/>
            </svg>
            <span className={styles.navText}>Requests</span>
          </NavLink>

          <NavLink to="/search" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="11" cy="11" r="7" stroke="currentColor" strokeWidth="2"/>
              <path d="M21 21l-4.35-4.35" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Search</span>
          </NavLink>

          {user?.roles?.includes('admin') && (
            <NavLink to="/admin/users" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
              <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <circle cx="12" cy="8" r="4" stroke="currentColor" strokeWidth="2"/>
                <path d="M16 20v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
                <path d="M20 20v-2a4 4 0 00-3-3.87M16 3.13a4 4 0 010 7.75" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
              </svg>
              <span className={styles.navText}>Admin</span>
            </NavLink>
          )}

          <NavLink to="/settings" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
              <line x1="12" y1="3" x2="12" y2="6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
              <line x1="12" y1="18" x2="12" y2="21" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
              <line x1="3" y1="12" x2="6" y2="12" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
              <line x1="18" y1="12" x2="21" y2="12" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Settings</span>
          </NavLink>
        </nav>

        <div className={styles.user}>
          <div className={styles.userInfo}>
            <div className={styles.userAvatar}>
              {user?.username?.[0]?.toUpperCase() || 'U'}
            </div>
            <span className={styles.userName}>{user?.username}</span>
          </div>
          <button type="button" onClick={handleLogout} className={styles.logoutButton}>
            <svg className={styles.logoutIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            <span>Sign Out</span>
          </button>
        </div>
      </aside>

      <main className={styles.main}>
        <div className={styles.content}>
          <Outlet />
        </div>
      </main>

      <div className={styles.player}>
        <div className={styles.playerPlaceholder}>
          <span>Player controls (coming soon)</span>
          <button type="button" onClick={handleOpenLyrics} className={styles.lyricsButton}>
            <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" width="16" height="16">
              <path d="M9 12h6M9 5v14" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            Lyrics
          </button>
        </div>
      </div>

      <LyricsModal
        isOpen={showLyrics}
        artist="Artist"
        title="Track"
        onClose={handleCloseLyrics}
      />
    </div>
  )
}
