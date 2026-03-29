import { useState, useEffect } from 'react'
import { subsonicApi } from '@/lib/subsonic-api'
import styles from './LyricsModal.module.css'

interface LyricsModalProps {
  isOpen: boolean
  artist: string
  title: string
  onClose: () => void
}

export default function LyricsModal({ isOpen, artist, title, onClose }: LyricsModalProps) {
  const [lyrics, setLyrics] = useState<string>('')
  const [isLoading, setIsLoading] = useState(false)

  useEffect(() => {
    if (isOpen && artist && title) {
      setIsLoading(true)
      subsonicApi.getLyrics(artist, title)
        .then((result) => {
          setLyrics(result.lyrics || 'No lyrics found')
        })
        .catch(() => {
          setLyrics('Failed to load lyrics')
        })
        .finally(() => {
          setIsLoading(false)
        })
    }
  }, [isOpen, artist, title])

  if (!isOpen) return null

  return (
    <div className={styles.overlay} onClick={onClose}>
      <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
        <div className={styles.header}>
          <h2 className={styles.title}>{title}</h2>
          <span className={styles.artist}>{artist}</span>
          <button type="button" onClick={onClose} className={styles.closeButton}>
            <svg viewBox="0 0 24 24" fill="none">
              <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
            </svg>
          </button>
        </div>
        <div className={styles.content}>
          {isLoading ? (
            <p className={styles.loading}>Loading lyrics...</p>
          ) : (
            <pre className={styles.lyrics}>{lyrics}</pre>
          )}
        </div>
      </div>
    </div>
  )
}
