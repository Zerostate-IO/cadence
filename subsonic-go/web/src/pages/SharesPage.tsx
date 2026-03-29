import { useState, useEffect } from 'react'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Share } from '@/lib/subsonic-types'
import styles from './SharesPage.module.css'
export default function SharesPage() {
  const [shares, setShares] = useState<Share[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchShares = async () => {
      try {
        const data = await subsonicApi.getShares()
        setShares(data)
      } catch (err) {
        console.error('Failed to fetch shares:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchShares()
  }, [])
  if (isLoading) {
    return <div className={styles.loading}>Loading shares...</div>
  }
  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Shares</h1>
      {shares.length === 0 ? (
        <p className={styles.empty}>No shares found</p>
      ) : (
        <div className={styles.grid}>
          {shares.map((share) => (
            <div key={share.id} className={styles.card}>
              <div className={styles.cardContent}>
                <h3 className={styles.cardTitle}>{share.description || share.username}</h3>
                <div className={styles.cardMeta}>
                  <span className={styles.cardInfo}>Created: {new Date(share.created).toLocaleDateString()}</span>
                  <span className={styles.cardInfo}>
                    Last visited: {share.lastVisited ? new Date(share.lastVisited).toLocaleDateString() : 'Never'}
                  </span>
                  <span className={styles.cardInfo}>Visits: {share.visitCount}</span>
                </div>
                <div className={styles.cardActions}>
                  <a href={share.url} target="_blank" rel="noopener noreferrer" className={styles.link}>
                    View Share
                  </a>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
