import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Song, Album, Artist } from '@/lib/subsonic-types'
import styles from './StarredPage.module.css'
type Tab = 'songs' | 'albums' | 'artists'
export default function StarredPage() {
  const [activeTab, setActiveTab] = useState<Tab>('songs')
  const [starred, setStarred] = useState<{ songs: Song[]; albums: Album[]; artists: Artist[] }>({
    songs: [],
    albums: [],
    artists: [],
  })
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchStarred = async () => {
      try {
        const data = await subsonicApi.getStarred()
        setStarred(data)
      } catch (err) {
        console.error('Failed to fetch starred:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchStarred()
  }, [])
  if (isLoading) {
    return <div className={styles.loading}>Loading starred items...</div>
  }
  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Starred</h1>
      <div className={styles.tabs}>
        <button
          type="button"
          className={`${styles.tab} ${activeTab === 'songs' ? styles.active : ''}`}
          onClick={() => setActiveTab('songs')}
        >
          Songs
        </button>
        <button
          type="button"
          className={`${styles.tab} ${activeTab === 'albums' ? styles.active : ''}`}
          onClick={() => setActiveTab('albums')}
        >
          Albums
        </button>
        <button
          type="button"
          className={`${styles.tab} ${activeTab === 'artists' ? styles.active : ''}`}
          onClick={() => setActiveTab('artists')}
        >
          Artists
        </button>
      </div>
      <div className={styles.content}>
        {activeTab === 'songs' && (
          starred.songs.length === 0 ? (
            <p className={styles.empty}>No starred songs</p>
          ) : (
            <ul className={styles.songList}>
              {starred.songs.map((song) => (
                <li key={song.id} className={styles.songItem}>
                  <span className={styles.songTitle}>{song.title}</span>
                  <span className={styles.songArtist}>{song.artist}</span>
                  <span className={styles.songDuration}>
                    {song.duration ? subsonicApi.formatDuration(song.duration) : ''}
                  </span>
                </li>
              ))}
            </ul>
          )
        )}
        {activeTab === 'albums' && (
          starred.albums.length === 0 ? (
            <p className={styles.empty}>No starred albums</p>
          ) : (
            <div className={styles.grid}>
              {starred.albums.map((album) => (
                <Link key={album.id} to={`/library/album/${album.id}`} className={styles.card}>
                  <div className={styles.cardCover}>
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
          )
        )}
        {activeTab === 'artists' && (
          starred.artists.length === 0 ? (
            <p className={styles.empty}>No starred artists</p>
          ) : (
            <div className={styles.grid}>
              {starred.artists.map((artist) => (
                <Link key={artist.id} to={`/library/artist/${artist.id}`} className={styles.card}>
                  <div className={styles.cardCover}>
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
          )
        )}
      </div>
    </div>
  )
}
