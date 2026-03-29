import { useParams } from 'react-router-dom'
import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Album, Song } from '@/lib/subsonic-types'
import styles from './AlbumDetailPage.module.css'

export default function AlbumDetailPage() {
  const { id } = useParams<{ id: string }>()
  const [album, setAlbum] = useState<Album | null>(null)
  const [songs, setSongs] = useState<Song[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchAlbum = async () => {
      if (!id) return
      try {
        const data = await subsonicApi.getAlbum(id)
        setAlbum(data.album)
        setSongs(data.songs)
      } catch (err) {
        console.error('Failed to fetch album:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchAlbum()
  }, [id])
  if (isLoading) {
    return <div className={styles.loading}>Loading album...</div>
  }
  if (!album) {
    return <div className={styles.error}>Album not found</div>
  }
  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <div className={styles.cover}>
          {album.coverArt ? (
            <img src={subsonicApi.getCoverArtUrl(album.coverArt, 300)} alt={album.name} />
          ) : (
            <div className={styles.placeholder}>
              <svg viewBox="0 0 24 24" fill="none">
                <rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" strokeWidth="2"/>
                <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
              </svg>
            </div>
          )}
        </div>
        <div className={styles.info}>
          <h1 className={styles.title}>{album.name}</h1>
          {album.artist && (
            <Link to={`/library/artist/${album.artistId}`} className={styles.artistLink}>
              {album.artist}
            </Link>
          )}
          <p className={styles.meta}>
            {album.year && <span>{album.year}</span>}
            {album.genre && <span>{album.genre}</span>}
            {album.songCount && <span>{album.songCount} songs</span>}
            {album.duration && <span>{subsonicApi.formatDuration(album.duration)}</span>}
          </p>
        </div>
      </div>
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>Tracks</h2>
        <ul className={styles.songList}>
          {songs.map((song, index) => (
            <li key={song.id} className={styles.songItem}>
              <span className={styles.trackNumber}>{song.track ?? index + 1}</span>
              <div className={styles.songInfo}>
                <span className={styles.songTitle}>{song.title}</span>
                <span className={styles.songDuration}>
                  {song.duration ? subsonicApi.formatDuration(song.duration) : ''}
                </span>
              </div>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
