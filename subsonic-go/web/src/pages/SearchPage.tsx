import { useState } from 'react'
import { Link } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Song, Album, Artist } from '@/lib/subsonic-types'
import styles from './SearchPage.module.css'

export default function SearchPage() {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<{ songs: Song[]; albums: Album[]; artists: Artist[] } | null>(null)
  const [isLoading, setIsLoading] = useState(false)

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!query.trim()) return

    setIsLoading(true)
    try {
      const searchResults = await subsonicApi.search(query)
      setResults(searchResults)
    } catch (err) {
      console.error('Search failed:', err)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Search</h1>
      
      <form onSubmit={handleSearch} className={styles.searchForm}>
        <input
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search for songs, albums, or artists..."
          className={styles.searchInput}
        />
        <button type="submit" disabled={isLoading} className={styles.searchButton}>
          {isLoading ? 'Searching...' : 'Search'}
        </button>
      </form>

      {results && (
        <div className={styles.results}>
          {results.artists.length > 0 && (
            <section className={styles.section}>
              <h2 className={styles.sectionTitle}>Artists</h2>
              <div className={styles.grid}>
                {results.artists.map((artist) => (
                  <Link key={artist.id} to={`/library/artist/${artist.id}`} className={styles.card}>
                    <div className={styles.artistCover}>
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
                    <p className={styles.cardMeta}>{artist.albumCount} albums</p>
                  </Link>
                ))}
              </div>
            </section>
          )}

          {results.albums.length > 0 && (
            <section className={styles.section}>
              <h2 className={styles.sectionTitle}>Albums</h2>
              <div className={styles.grid}>
                {results.albums.map((album) => (
                  <Link key={album.id} to={`/library/album/${album.id}`} className={styles.card}>
                    <div className={styles.albumCover}>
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
            </section>
          )}

          {results.songs.length > 0 && (
            <section className={styles.section}>
              <h2 className={styles.sectionTitle}>Songs</h2>
              <ul className={styles.songList}>
                {results.songs.map((song) => (
                  <li key={song.id} className={styles.songItem}>
                    <span className={styles.songTitle}>{song.title}</span>
                    <span className={styles.songArtist}>{song.artist}</span>
                    <span className={styles.songDuration}>{song.duration ? subsonicApi.formatDuration(song.duration) : ''}</span>
                  </li>
                ))}
              </ul>
            </section>
          )}

          {results.artists.length === 0 && results.albums.length === 0 && results.songs.length === 0 && (
            <p className={styles.noResults}>No results found for "{query}"</p>
          )}
        </div>
      )}
    </div>
  )
}
