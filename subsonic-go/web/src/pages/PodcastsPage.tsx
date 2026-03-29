import { useState, useEffect } from 'react'
import { subsonicApi } from '@/lib/subsonic-api'
import type { PodcastChannel } from '@/lib/subsonic-types'
import styles from './PodcastsPage.module.css'
export default function PodcastsPage() {
  const [podcasts, setPodcasts] = useState<PodcastChannel[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchPodcasts = async () => {
      try {
        const data = await subsonicApi.getPodcasts()
        setPodcasts(data)
      } catch (err) {
        console.error('Failed to fetch podcasts:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchPodcasts()
  }, [])
  if (isLoading) {
    return <div className={styles.loading}>Loading podcasts...</div>
  }
  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Podcasts</h1>
      {podcasts.length === 0 ? (
        <div className={styles.empty}>
          <div className={styles.emptyIcon}>
            <svg viewBox="0 0 24 24" fill="none">
              <circle cx="12" cy="12" r="2" stroke="currentColor" strokeWidth="2"/>
              <path d="M12 2a10 10 0 0110 10M12 2a10 10 0 00-10 10M12 6a6 6 0 016 6M12 6a6 6 0 00-6 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
            </svg>
          </div>
          <p>No podcasts subscribed</p>
        </div>
      ) : (
        <ul className={styles.list}>
          {podcasts.map((podcast) => (
            <li key={podcast.id} className={styles.item}>
              <div className={styles.cover}>
                {podcast.coverArt ? (
                  <img src={subsonicApi.getCoverArtUrl(podcast.coverArt, 200)} alt={podcast.title ?? 'Untitled'} />
                ) : (
                  <div className={styles.placeholder}>
                    <svg viewBox="0 0 24 24" fill="none">
                      <circle cx="12" cy="12" r="2" stroke="currentColor" strokeWidth="2"/>
                      <path d="M12 2a10 10 0 0110 10M12 2a10 10 0 00-10 10M12 6a6 6 0 016 6M12 6a6 6 0 00-6 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
                    </svg>
                  </div>
                )}
              </div>
              <div className={styles.info}>
                <h3 className={styles.itemTitle}>{podcast.title ?? 'Untitled'}</h3>
                <p className={styles.meta}>{podcast.description || 'No description'}</p>
                <p className={styles.episodes}>{podcast.episodeCount ?? 0} episodes</p>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
