import { Outlet, NavLink } from 'react-router-dom'
import { useAuth } from '@/features/auth/AuthContext'
import styles from './MainLayout.module.css'

/**
 * Main application layout with sidebar navigation.
 */
export default function MainLayout() {
  const { user, logout } = useAuth()

  const handleLogout = () => {
    logout()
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
              <path d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            <span className={styles.navText}>Home</span>
          </NavLink>

          <NavLink to="/search" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="11" cy="11" r="7" stroke="currentColor" strokeWidth="2"/>
              <path d="M21 21l-4.35-4.35" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Search</span>
          </NavLink>

          <NavLink to="/library" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2 0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            <span className={styles.navText}>Library</span>
          </NavLink>

          <NavLink to="/playlists" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M4 6h16M4 10h16M4 14h16M4 18h16" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            <span className={styles.navText}>Playlists</span>
          </NavLink>

          <NavLink to="/settings" className={({ isActive }) => `${styles.navLink} ${isActive ? styles.active : ''}`}>
            <svg className={styles.navIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.143.907 2.57.697 3.543.697.832 0 1.536-.697 2.543-.697a1.724-1.724 0 2.573-1.066 1.143-.907 1.143-2.163 0-1.756-1.756-3.35 0a1.724-1.724 0-2.573 1.066c-1.143.907-2.57.697-3.543.697-.832 0-1.536.697-2.543.697a1.724 1.724 0 2.573 1.066c1.143.907 1.143 2.163 0 1.756 1.756 3.35 0z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
              <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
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
          <button onClick={handleLogout} className={styles.logoutButton}>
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
        </div>
      </div>
    </div>
  )
}
