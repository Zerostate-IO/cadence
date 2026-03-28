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
          <Link to="/library" className={styles.browseLink}>
            <svg className={styles.browseIcon} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M3 6a3 3 0h14a3 3h14a2 2 0 3 3h14a2-2V6z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
              <path d="M9 9h6a3 3 0 0 6 3 3h6l-3 3-3 3z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
            Browse Library
          </Link>
        </div>
      </div>
    </div>
  )
}
