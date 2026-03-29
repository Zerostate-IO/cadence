import { useState, useEffect, useCallback } from 'react'
import { useParams } from 'react-router-dom'
import { subsonicApi } from '@/lib/subsonic-api'
import type { Song } from '@/lib/subsonic-types'
import styles from './PlaylistDetailPage.module.css'

function formatDuration(seconds: number): string {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${mins}:${secs.toString().padStart(2, '0')}`
}

export default function PlaylistDetailPage() {
  const { id } = useParams<{ id: string }>()
  const [name, setName] = useState<string>('')
  const [songs, setSongs] = useState<Song[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [isEditing, setIsEditing] = useState(false)
  const [editName, setEditName] = useState('')
  const [error, setError] = useState<string | null>(null)

  const fetchPlaylist = useCallback(async () => {
    if (!id) return

    setIsLoading(true)
    try {
      const data = await subsonicApi.getPlaylist(id)
      setName(data.name)
      setSongs(data.entry ?? [])
    } catch (err) {
      console.error('Failed to fetch playlist:', err)
    } finally {
      setIsLoading(false)
    }
  }, [id])

  useEffect(() => {
    fetchPlaylist()
  }, [fetchPlaylist])

  const handleStartEdit = () => {
    setEditName(name)
    setIsEditing(true)
    setError(null)
  }

  const handleSaveName = async () => {
    if (!id || !editName.trim()) return

    setIsSaving(true)
    setError(null)

    try {
      await subsonicApi.updatePlaylist(id, { name: editName.trim() })
      setName(editName.trim())
      setIsEditing(false)
    } catch (err) {
      console.error('Failed to rename playlist:', err)
      setError(err instanceof Error ? err.message : 'Failed to rename playlist')
    } finally {
      setIsSaving(false)
    }
  }

  const handleRemoveTrack = async (index: number) => {
    if (!id) return

    setIsSaving(true)
    setError(null)

    try {
      await subsonicApi.updatePlaylist(id, { songIndexesToRemove: [index] })
      await fetchPlaylist()
    } catch (err) {
      console.error('Failed to remove track:', err)
      setError(err instanceof Error ? err.message : 'Failed to remove track')
    } finally {
      setIsSaving(false)
    }
  }

  const handleCancelEdit = () => {
    setIsEditing(false)
    setEditName('')
    setError(null)
  }

  if (isLoading) {
    return <div className={styles.loading}>Loading playlist...</div>
  }

  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <h1 className={styles.title}>{name}</h1>
        <button
          type="button"
          className={styles.editButton}
          onClick={handleStartEdit}
          disabled={isSaving}
        >
          Edit
        </button>
      </div>

      {error && <div className={styles.error}>{error}</div>}

      {isEditing ? (
        <div className={styles.editControls}>
          <input
            type="text"
            value={editName}
            onChange={(e) => setEditName(e.target.value)}
            className={styles.editInput}
            placeholder="Rename playlist"
            disabled={isSaving}
          />
          <div className={styles.buttonRow}>
            <button
              type="button"
              className={styles.saveButton}
              onClick={handleSaveName}
              disabled={isSaving || !editName.trim()}
            >
              {isSaving ? 'Saving...' : 'Save'}
            </button>
            <button
              type="button"
              className={styles.cancelButton}
              onClick={handleCancelEdit}
              disabled={isSaving}
            >
              Cancel
            </button>
          </div>
        </div>
      ) : (
        <section className={styles.section}>
          <h2 className={styles.sectionTitle}>Tracks</h2>
          {songs.length === 0 ? (
            <p className={styles.empty}>This playlist is empty</p>
          ) : (
            <ul className={styles.songList}>
              {songs.map((song, index) => (
                <li key={song.id} className={styles.songItem}>
                  <span className={styles.trackNumber}>{index + 1}</span>
                  <div className={styles.songInfo}>
                    <div className={styles.songDetails}>
                      <span className={styles.songTitle}>{song.title}</span>
                      {song.artist && (
                        <span className={styles.songArtist}>{song.artist}</span>
                      )}
                    </div>
                    {song.duration && (
                      <span className={styles.songDuration}>
                        {formatDuration(song.duration)}
                      </span>
                    )}
                  </div>
                  <button
                    type="button"
                    className={styles.removeButton}
                    onClick={() => handleRemoveTrack(index)}
                    disabled={isSaving}
                  >
                    Remove
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
    </div>
  )
}
