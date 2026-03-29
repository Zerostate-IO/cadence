import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Artist } from '@/lib/subsonic-types'
import styles from './ArtistsPage.module.css'

export default function ArtistsPage() {
  const [artists, setArtists] = useState<Artist[]>([])
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const fetchArtists = async () => {
      try {
        const data = await subsonicApi.getArtists()
        setArtists(data)
      } catch (err) {
        console.error('Failed to fetch artists:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchArtists()
  }, [])

  if (isLoading) {
    return <div className={styles.loading}>Loading artists...</div>
  }
  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <h1 className={styles.title}>Artists</h1>
      </div>
      {artists.length === 0 ? (
        <p className={styles.empty}>No artists found</p>
      ) : (
        <div className={styles.grid}>
          {artists.map((artist) => (
            <Link key={artist.id} to={`/library/artist/${artist.id}`} className={styles.card}>
              <div className={styles.cover}>
                {artist.coverArt ? (
                  <img src={subsonicApi.getCoverArtUrl(artist.coverArt, 200)} alt={artist.name} />
                ) : (
                  <div className={styles.placeholder}>
                    <svg viewBox="0 0 24 24" fill="none">
                      <circle cx="12" cy="8" r="4" stroke="currentColor" strokeWidth="2"/>
                      <path d="M4 20c0-4 4-6 8-6s8 2 8 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
                    </svg>
                  </div>
                )}
              </div>
              <h3 className={styles.cardTitle}>{artist.name}</h3>
              <p className={styles.cardMeta}>{artist.albumCount ?? 0} albums</p>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
