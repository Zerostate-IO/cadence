import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Album } from '@/lib/subsonic-types'
import styles from './AlbumsPage.module.css'

export default function AlbumsPage() {
  const [albums, setAlbums] = useState<Album[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchAlbums = async () => {
      try {
        const data = await subsonicApi.getAlbums()
        setAlbums(data)
      } catch (err) {
        console.error('Failed to fetch albums:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchAlbums()
  }, [])
  if (isLoading) {
    return <div className={styles.loading}>Loading albums...</div>
  }
  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <h1 className={styles.title}>Albums</h1>
      </div>
      {albums.length === 0 ? (
        <p className={styles.empty}>No albums found</p>
      ) : (
        <div className={styles.grid}>
          {albums.map((album) => (
            <Link key={album.id} to={`/library/album/${album.id}`} className={styles.card}>
              <div className={styles.cover}>
                {album.coverArt ? (
                  <img src={subsonicApi.getCoverArtUrl(album.coverArt, 200)} alt={album.name} />
                ) : (
                  <div className={styles.placeholder}>
                    <svg viewBox="0 0 24 24" fill="none">
                      <rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" strokeWidth="2"/>
                      <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
                    </svg>
                  </div>
                )}
              </div>
              <h3 className={styles.cardTitle}>{album.name}</h3>
              <p className={styles.cardMeta}>{album.artist}</p>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
