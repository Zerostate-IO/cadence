import { useParams } from 'react-router-dom'
import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Artist, Album } from '@/lib/subsonic-types'
import styles from './ArtistDetailPage.module.css'

export default function ArtistDetailPage() {
  const { id } = useParams<{ id: string }>()
  const [artist, setArtist] = useState<Artist | null>(null)
  const [albums, setAlbums] = useState<Album[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchArtist = async () => {
      if (!id) return
      try {
        const data = await subsonicApi.getArtist(id)
        setArtist(data.artist)
        setAlbums(data.albums)
      } catch (err) {
        console.error('Failed to fetch artist:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchArtist()
  }, [id])
  if (isLoading) {
    return <div className={styles.loading}>Loading artist...</div>
  }
  if (!artist) {
    return <div className={styles.error}>Artist not found</div>
  }
  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <div className={styles.cover}>
          {artist.coverArt ? (
            <img src={subsonicApi.getCoverArtUrl(artist.coverArt, 300)} alt={artist.name} />
          ) : (
            <div className={styles.placeholder}>
              <svg viewBox="0 0 24 24" fill="none">
                <circle cx="12" cy="8" r="4" stroke="currentColor" strokeWidth="2"/>
                <path d="M4 20c0-4 4-6 8-6s8 2 8 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
              </svg>
            </div>
          )}
        </div>
        <div className={styles.info}>
          <h1 className={styles.title}>{artist.name}</h1>
          <p className={styles.meta}>{artist.albumCount ?? 0} albums</p>
        </div>
      </div>
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>Albums</h2>
        <div className={styles.grid}>
          {albums.map((album) => (
            <Link key={album.id} to={`/library/album/${album.id}`} className={styles.card}>
              <div className={styles.cardCover}>
                {album.coverArt ? (
                  <img src={subsonicApi.getCoverArtUrl(album.coverArt, 200)} alt={album.name} />
                ) : (
                  <div className={styles.cardPlaceholder}>
                    <svg viewBox="0 0 24 24" fill="none">
                      <rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" strokeWidth="2"/>
                      <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
                    </svg>
                  </div>
                )}
              </div>
              <h3 className={styles.cardTitle}>{album.name}</h3>
              <p className={styles.cardMeta}>{album.year ?? ''}</p>
            </Link>
          ))}
        </div>
      </section>
    </div>
  )
}
