import { useState, useEffect } from 'react'
import { subsonicApi } from '@/lib/subsonic-api'
import type { User } from '@/lib/subsonic-types'
import styles from './AdminUsersPage.module.css'

export default function AdminUsersPage() {
  const [users, setUsers] = useState<User[]>([])
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const fetchUsers = async () => {
      try {
        const data = await subsonicApi.getUsers()
        setUsers(data)
      } catch (err) {
        console.error('Failed to fetch users:', err)
      } finally {
        setIsLoading(false)
      }
    }
    fetchUsers()
  }, [])

  if (isLoading) {
    return <div className={styles.loading}>Loading users...</div>
  }

  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <h1 className={styles.title}>Users</h1>
      </div>

      {users.length === 0 ? (
        <p className={styles.empty}>No users found</p>
      ) : (
        <div className={styles.table}>
          <div className={styles.tableHeader}>
            <div className={styles.cell}>Username</div>
            <div className={styles.cell}>Email</div>
            <div className={styles.cell}>Admin</div>
            <div className={styles.cell}>Roles</div>
          </div>
          {users.map((user) => (
            <div key={user.username} className={styles.row}>
              <div className={styles.cell}>{user.username}</div>
              <div className={styles.cell}>{user.email || '-'}</div>
              <div className={styles.cell}>{user.adminRole ? 'Yes' : 'No'}</div>
              <div className={styles.cell}>
                {[
                  user.streamRole && 'Stream',
                  user.downloadRole && 'Download',
                  user.uploadRole && 'Upload',
                  user.playlistRole && 'Playlist',
                  user.shareRole && 'Share',
                  user.podcastRole && 'Podcast',
                ].filter(Boolean).join(', ') || 'None'}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
