import { Link } from 'react-router-dom'
import styles from './HomePage.module.css'

export default function HomePage() {
  return (
    <div className={styles.container}>
      <div className={styles.hero}>
        <h1 className={styles.title}>Welcome to Subsonic</h1>
        <p className={styles.subtitle}>
          Stream your music, anywhere
        </p>
        <div className={styles.quickActions}>
          <Link to="/search" className={styles.searchLink}>
            <svg className={styles.searchIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="11" cy="11" r="7" stroke="currentColor" strokeWidth="2"/>
              <path d="M21 21l-4.35-4.35" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
            Search Music
          </Link>
          <Link to="/settings" className={styles.browseLink}>
            <svg className={styles.browseIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
              <line x1="12" y1="6" x2="18" y2="6" stroke="currentColor" strokeWidth="2"/>
              <line x1="12" y1="12" x2="18" y2="12" stroke="currentColor" strokeWidth="2"/>
              <line x1="12" y1="18" x2="18" y2="18" stroke="currentColor" strokeWidth="2"/>
              <line x1="6" y1="12" x2="18" y2="12" stroke="currentColor" strokeWidth="2"/>
              <line x1="18" y1="6" x2="18" y2="18" stroke="currentColor" strokeWidth="2"/>
            </svg>
            Settings
          </Link>
        </div>
      </div>
    </div>
  )
}
