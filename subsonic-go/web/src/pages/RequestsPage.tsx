import { useState, useEffect, useCallback } from 'react'
import { harmoniaApi } from '@/lib/harmonia-api'
import type { SearchItem, LocalRequest, ItemType, RequestStatus } from '@/lib/harmonia-api'
import styles from './RequestsPage.module.css'

const ITEM_TYPE_LABELS: Record<ItemType, string> = {
  album: 'Album',
  track: 'Track',
  book: 'Book / Audiobook',
  artist: 'Artist',
}

const STATUS_LABELS: Record<RequestStatus, string> = {
  submitted: 'Requested',
  pending_review: 'Review',
  approved: 'Downloading',
  fulfilling: 'Downloading',
  available: 'Available',
  failed: 'Failed',
  cancelled: 'Cancelled',
}

type StatusTab = 'all' | 'requested' | 'review' | 'downloading' | 'available' | 'failed'

const STATUS_TABS: { key: StatusTab; label: string }[] = [
  { key: 'all', label: 'All' },
  { key: 'requested', label: 'Requested' },
  { key: 'review', label: 'Review' },
  { key: 'downloading', label: 'Downloading' },
  { key: 'available', label: 'Available' },
  { key: 'failed', label: 'Failed' },
]

function statusToTab(status: RequestStatus): StatusTab {
  switch (status) {
    case 'submitted': return 'requested'
    case 'pending_review': return 'review'
    case 'approved':
    case 'fulfilling': return 'downloading'
    case 'available': return 'available'
    case 'failed': return 'failed'
    case 'cancelled': return 'all'
  }
}

function statusClass(status: RequestStatus): string {
  switch (status) {
    case 'available':
      return styles.statusAvailable ?? ''
    case 'failed':
    case 'cancelled':
      return styles.statusFailed ?? ''
    case 'fulfilling':
    case 'approved':
      return styles.statusActive ?? ''
    default:
      return styles.statusPending ?? ''
  }
}

function formatRelativeTime(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime()
  const minutes = Math.floor(diff / 60000)
  if (minutes < 1) return 'just now'
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

function ItemTypeIcon({ type }: { type: ItemType }) {
  switch (type) {
    case 'album':
      return (
        <svg viewBox="0 0 24 24" fill="none" className={styles.itemTypeIcon}>
          <rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" strokeWidth="2"/>
          <circle cx="12" cy="12" r="3" stroke="currentColor" strokeWidth="2"/>
        </svg>
      )
    case 'track':
      return (
        <svg viewBox="0 0 24 24" fill="none" className={styles.itemTypeIcon}>
          <path d="M9 18V5l12-2v13" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
          <circle cx="6" cy="18" r="3" stroke="currentColor" strokeWidth="2"/>
          <circle cx="18" cy="16" r="3" stroke="currentColor" strokeWidth="2"/>
        </svg>
      )
    case 'book':
      return (
        <svg viewBox="0 0 24 24" fill="none" className={styles.itemTypeIcon}>
          <path d="M4 19.5A2.5 2.5 0 016.5 17H20" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
          <path d="M6.5 2H20v20H6.5A2.5 2.5 0 014 19.5v-15A2.5 2.5 0 016.5 2z" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
        </svg>
      )
    case 'artist':
      return (
        <svg viewBox="0 0 24 24" fill="none" className={styles.itemTypeIcon}>
          <circle cx="12" cy="8" r="4" stroke="currentColor" strokeWidth="2"/>
          <path d="M4 20c0-4 4-6 8-6s8 2 8 6" stroke="currentColor" strokeWidth="2" strokeLinecap="round"/>
        </svg>
      )
  }
}

export default function RequestsPage() {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<SearchItem[] | null>(null)
  const [hasMore, setHasMore] = useState(false)
  const [cursor, setCursor] = useState('')
  const [isSearching, setIsSearching] = useState(false)
  const [searchError, setSearchError] = useState<string | null>(null)

  const [myRequests, setMyRequests] = useState<LocalRequest[]>([])
  const [isLoadingRequests, setIsLoadingRequests] = useState(true)
  const [submittingIds, setSubmittingIds] = useState<Set<string>>(new Set())
  const [retryingIds, setRetryingIds] = useState<Set<string>>(new Set())
  const [actionFeedback, setActionFeedback] = useState<{ id: string; message: string } | null>(null)
  const [activeTab, setActiveTab] = useState<StatusTab>('all')

  const loadMyRequests = useCallback(async () => {
    try {
      const resp = await harmoniaApi.listMyRequests()
      setMyRequests(resp.requests ?? [])
    } catch {
      setMyRequests([])
    } finally {
      setIsLoadingRequests(false)
    }
  }, [])

  useEffect(() => {
    loadMyRequests()
  }, [loadMyRequests])

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!query.trim() || query.trim().length < 2) return

    setIsSearching(true)
    setSearchError(null)
    setCursor('')
    try {
      const resp = await harmoniaApi.search(query.trim())
      setResults(resp.items)
      setHasMore(resp.has_more)
      setCursor(resp.cursor)
    } catch (err) {
      setSearchError(err instanceof Error ? err.message : 'Search failed')
      setResults(null)
    } finally {
      setIsSearching(false)
    }
  }

  const handleLoadMore = async () => {
    if (!cursor) return
    try {
      const resp = await harmoniaApi.search(query.trim(), undefined, undefined, cursor)
      setResults(prev => prev ? [...prev, ...resp.items] : resp.items)
      setHasMore(resp.has_more)
      setCursor(resp.cursor)
    } catch (err) {
      setSearchError(err instanceof Error ? err.message : 'Failed to load more')
    }
  }

  const handleSubmitRequest = async (item: SearchItem) => {
    setSubmittingIds(prev => new Set(prev).add(item.provider_id))
    setActionFeedback(null)
    try {
      await harmoniaApi.submitRequest({
        item_type: item.item_type,
        provider_id: item.provider_id,
      })
      setActionFeedback({ id: item.provider_id, message: 'Request submitted!' })
      await loadMyRequests()
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Failed to submit'
      setActionFeedback({ id: item.provider_id, message: msg })
    } finally {
      setSubmittingIds(prev => {
        const next = new Set(prev)
        next.delete(item.provider_id)
        return next
      })
    }
  }

  const handleCancelRequest = async (localId: string) => {
    setActionFeedback(null)
    try {
      await harmoniaApi.cancelRequest(localId)
      setActionFeedback({ id: localId, message: 'Request cancelled' })
      await loadMyRequests()
    } catch (err) {
      setActionFeedback({ id: localId, message: err instanceof Error ? err.message : 'Failed to cancel' })
    }
  }

  const handleRetryRequest = async (req: LocalRequest) => {
    setRetryingIds(prev => new Set(prev).add(req.local_id))
    setActionFeedback(null)
    try {
      await harmoniaApi.cancelRequest(req.local_id)
      await harmoniaApi.submitRequest({
        item_type: req.item_type,
        provider_id: req.provider_id,
      })
      setActionFeedback({ id: req.local_id, message: 'Retry submitted!' })
      await loadMyRequests()
    } catch (err) {
      setActionFeedback({ id: req.local_id, message: err instanceof Error ? err.message : 'Retry failed' })
    } finally {
      setRetryingIds(prev => {
        const next = new Set(prev)
        next.delete(req.local_id)
        return next
      })
    }
  }

  const isItemRequested = (providerId: string): boolean =>
    myRequests.some(
      r => r.provider_id === providerId && !['available', 'failed', 'cancelled'].includes(r.last_known_status),
    )

  const filteredRequests = activeTab === 'all'
    ? myRequests
    : myRequests.filter(r => statusToTab(r.last_known_status) === activeTab)

  return (
    <div className={styles.container}>
      <h1 className={styles.title}>Requests</h1>

      <section className={styles.searchSection}>
        <form onSubmit={handleSearch} className={styles.searchForm}>
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Find music or audiobooks to request"
            className={styles.searchInput}
            minLength={2}
          />
          <button type="submit" disabled={isSearching || query.trim().length < 2} className={styles.searchButton}>
            {isSearching ? 'Searching...' : 'Search'}
          </button>
        </form>

        {searchError && <div className={styles.error}>{searchError}</div>}

        {results !== null && (
          <div className={styles.results}>
            {results.length === 0 ? (
              <p className={styles.noResults}>No results found for "{query}"</p>
            ) : (
              <>
                <ul className={styles.resultList}>
                  {results.map((item) => {
                    const isLocal = item.local_availability?.available_locally
                    const isRequested = isItemRequested(item.provider_id)
                    const isSubmitting = submittingIds.has(item.provider_id)

                    return (
                      <li key={item.provider_id} className={`${styles.resultItem} ${isLocal ? styles.resultLocal : ''}`}>
                        <div className={styles.itemInfo}>
                          <div className={styles.itemTypeIconWrap}>
                            <ItemTypeIcon type={item.item_type} />
                          </div>
                          <div className={styles.itemText}>
                            <span className={styles.itemTitle}>{item.title}</span>
                            <span className={styles.itemMeta}>
                              {item.artist && <>{item.artist} &middot; </>}
                              {ITEM_TYPE_LABELS[item.item_type]}
                              {item.year ? ` · ${item.year}` : ''}
                            </span>
                          </div>
                        </div>

                        <div className={styles.itemActions}>
                          {isLocal ? (
                            <span className={styles.availableBadge}>Available</span>
                          ) : isRequested ? (
                            <span className={styles.requestedBadge}>Requested</span>
                          ) : (
                            <button
                              type="button"
                              onClick={() => handleSubmitRequest(item)}
                              disabled={isSubmitting}
                              className={styles.requestButton}
                            >
                              {isSubmitting ? 'Submitting...' : 'Request'}
                            </button>
                          )}
                          {actionFeedback?.id === item.provider_id && (
                            <span className={styles.feedback}>{actionFeedback.message}</span>
                          )}
                        </div>
                      </li>
                    )
                  })}
                </ul>
                {hasMore && (
                  <button type="button" onClick={handleLoadMore} className={styles.loadMoreButton}>
                    Load More
                  </button>
                )}
              </>
            )}
          </div>
        )}
      </section>

      <section className={styles.myRequestsSection}>
        <h2 className={styles.sectionTitle}>My Requests</h2>

        {!isLoadingRequests && myRequests.length > 0 && (
          <div className={styles.tabs} role="tablist">
            {STATUS_TABS.map(tab => (
              <button
                key={tab.key}
                role="tab"
                type="button"
                aria-selected={activeTab === tab.key}
                onClick={() => setActiveTab(tab.key)}
                className={`${styles.tab} ${activeTab === tab.key ? styles.tabActive : ''}`}
              >
                {tab.label}
              </button>
            ))}
          </div>
        )}

        {isLoadingRequests ? (
          <p className={styles.loadingText}>Loading your requests...</p>
        ) : myRequests.length === 0 ? (
          <p className={styles.emptyText}>
            You haven't made any requests yet. Search above to find something you'd like.
          </p>
        ) : filteredRequests.length === 0 ? (
          <p className={styles.emptyText}>No requests match this filter.</p>
        ) : (
          <ul className={styles.requestList}>
            {filteredRequests.map((req) => {
              const canCancel = !['available', 'failed', 'cancelled'].includes(req.last_known_status)
              const canRetry = req.last_known_status === 'failed'
              const isRetrying = retryingIds.has(req.local_id)

              return (
                <li key={req.local_id} className={styles.requestItem}>
                  <div className={styles.requestInfo}>
                    <span className={styles.requestSummary}>
                      {req.entity_summary || req.provider_id}
                    </span>
                    <span className={styles.requestMeta}>
                      {req.item_type} &middot; {formatRelativeTime(req.created_at)}
                    </span>
                  </div>
                  <div className={styles.requestActions}>
                    <span className={`${styles.statusBadge} ${statusClass(req.last_known_status)}`}>
                      {STATUS_LABELS[req.last_known_status]}
                    </span>
                    {canRetry && (
                      <button
                        type="button"
                        onClick={() => handleRetryRequest(req)}
                        disabled={isRetrying}
                        className={styles.retryButton}
                      >
                        {isRetrying ? 'Retrying...' : 'Retry'}
                      </button>
                    )}
                    {canCancel && (
                      <button
                        type="button"
                        onClick={() => handleCancelRequest(req.local_id)}
                        className={styles.cancelButton}
                      >
                        Cancel
                      </button>
                    )}
                    {actionFeedback?.id === req.local_id && (
                      <span className={styles.feedback}>{actionFeedback.message}</span>
                    )}
                  </div>
                </li>
              )
            })}
          </ul>
        )}
      </section>
    </div>
  )
}
