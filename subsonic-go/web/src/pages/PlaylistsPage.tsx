import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Playlist } from '@/lib/subsonic-types'
import styles from './PlaylistsPage.module.css'

export default function PlaylistsPage() {
  const [playlists, setPlaylists] = useState<Playlist[]>([])
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const fetchPlaylists = async () => {
      try {
        const data = await subsonicApi.getPlaylists()
        setPlaylists(data)
      } catch (err) {
        console.error('Failed to fetch playlists:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchPlaylists()
  }, [])

  if (isLoading) {
    return <div className={styles.loading}>Loading playlists...</div>
  }

  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <h1 className={styles.title}>Playlists</h1>
      </div>

      {playlists.length === 0 ? (
        <p className={styles.empty}>No playlists yet</p>
      ) : (
        <div className={styles.grid}>
          {playlists.map((playlist) => (
            <Link key={playlist.id} to={`/playlists/${playlist.id}`} className={styles.card}>
              <div className={styles.cover}>
                {playlist.coverArt ? (
                  <img src={subsonicApi.getCoverArtUrl(playlist.coverArt, 200)} alt={playlist.name} />
                ) : (
                  <div className={styles.placeholder}>
                    <svg viewBox="0 0 24 24" fill="none">
                      <path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
                    </svg>
                  </div>
                )}
              </div>
              <h3 className={styles.cardTitle}>{playlist.name}</h3>
              <p className={styles.cardMeta}>
                {playlist.songCount} songs • {playlist.duration ? subsonicApi.formatDuration(playlist.duration) : ''}
              </p>
              {playlist.comment && <p className={styles.comment}>{playlist.comment}</p>}
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
