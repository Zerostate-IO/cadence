import { useState, useEffect } from 'react'
import { subsonicApi } from '@/lib/subsonic-api'
import type { InternetRadioStation } from '@/lib/subsonic-types'
import styles from './RadioPage.module.css'
export default function RadioPage() {
  const [stations, setStations] = useState<InternetRadioStation[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchStations = async () => {
      try {
        const data = await subsonicApi.getInternetRadioStations()
        setStations(data)
      } catch (err) {
        console.error('Failed to fetch radio stations:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchStations()
  }, [])
  if (isLoading) {
    return <div className={styles.loading}>Loading radio stations...</div>
  }
  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Internet Radio</h1>
      {stations.length === 0 ? (
        <div className={styles.empty}>
          <div className={styles.emptyIcon}>
            <svg viewBox="0 0 24 24" fill="none">
              <rect x="2" y="7" width="20" height="14" rx="2" stroke="currentColor" strokeWidth="2"/>
              <circle cx="8" cy="14" r="2" stroke="currentColor" strokeWidth="2"/>
              <path d="M16 11h2M16 15h-2" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
          </div>
          <p>No radio stations configured</p>
        </div>
      ) : (
        <ul className={styles.list}>
          {stations.map((station) => (
            <li key={station.id} className={styles.item}>
              <div className={styles.info}>
                <h3 className={styles.name}>{station.name}</h3>
                <p className={styles.url}>{station.streamUrl}</p>
                {station.homepageUrl && (
                  <a href={station.homepageUrl} target="_blank" rel="noopener noreferrer" className={styles.link}>
                    Visit Homepage
                  </a>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
