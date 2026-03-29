import { useState, useEffect } from 'react'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Bookmark } from '@/lib/subsonic-types'
import styles from './BookmarksPage.module.css'
export default function BookmarksPage() {
  const [bookmarks, setBookmarks] = useState<Bookmark[]>([])
  const [isLoading, setIsLoading] = useState(true)
  useEffect(() => {
    const fetchBookmarks = async () => {
      try {
        const data = await subsonicApi.getBookmarks()
        setBookmarks(data)
      } catch (err) {
        console.error('Failed to fetch bookmarks:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchBookmarks()
  }, [])
  if (isLoading) {
    return <div className={styles.loading}>Loading bookmarks...</div>
  }
  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Bookmarks</h1>
      {bookmarks.length === 0 ? (
        <div className={styles.empty}>
          <div className={styles.emptyIcon}>
            <svg viewBox="0 0 24 24" fill="none">
              <path d="M19 21l-7-5-7 5V5a2 2 0 012-2h10a2 2 0 012 2z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
          </div>
          <p>No bookmarks yet</p>
        </div>
      ) : (
        <ul className={styles.list}>
          {bookmarks.map((bookmark) => (
            <li key={bookmark.entry.id} className={styles.item}>
              <div className={styles.cover}>
                {bookmark.entry.coverArt ? (
                  <img src={subsonicApi.getCoverArtUrl(bookmark.entry.coverArt, 80)} alt={bookmark.entry.title} />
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
                <h3 className={styles.itemTitle}>{bookmark.entry.title}</h3>
                <p className={styles.meta}>
                  {bookmark.entry.artist && <span>{bookmark.entry.artist}</span>}
                  <span className={styles.position}>
                    Position: {subsonicApi.formatDuration(bookmark.position)}
                  </span>
                </p>
                {bookmark.comment && <p className={styles.comment}>{bookmark.comment}</p>}
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
