/**
 * API client for the Harmonia request features.
 *
 * Uses the subsonic-go backend proxy at /api/harmonia/*.
 * Does NOT call Harmonia directly from the browser.
 */

import { api } from './api'

export type ItemType = 'album' | 'track' | 'book' | 'artist'

export type RequestStatus =
  | 'submitted'
  | 'pending_review'
  | 'approved'
  | 'fulfilling'
  | 'available'
  | 'failed'
  | 'cancelled'

export interface LocalAvailability {
  available_locally: boolean
  match_type: string
  local_item_id: string
}

export interface SearchItem {
  provider_id: string
  item_type: ItemType
  title: string
  artist?: string
  year?: number
  thumbnail_url?: string
  metadata?: Record<string, unknown>
  local_availability?: LocalAvailability | null
}

export interface SearchResponse {
  items: SearchItem[]
  total: number
  cursor: string
  has_more: boolean
}

export interface LocalRequest {
  local_id: string
  harmonia_request_id: string
  requester_user_id: string
  provider_id: string
  item_type: ItemType
  entity_summary: string
  last_known_status: RequestStatus
  last_sync_time: string
  error_message: string
  created_at: string
}

export interface ListRequestsResponse {
  requests: LocalRequest[]
}

export interface SubmitRequestPayload {
  item_type: ItemType
  provider_id: string
  notes?: string
}

export interface HarmoniaStatus {
  enabled: boolean
  healthy: boolean
}

export const harmoniaApi = {
  search(query: string, type?: ItemType, limit?: number, cursor?: string): Promise<SearchResponse> {
    const params = new URLSearchParams({ q: query })
    if (type) params.set('type', type)
    if (limit) params.set('limit', String(limit))
    if (cursor) params.set('cursor', cursor)
    return api.get<SearchResponse>(`/api/harmonia/search?${params.toString()}`)
  },

  listMyRequests(): Promise<ListRequestsResponse> {
    return api.get<ListRequestsResponse>('/api/harmonia/requests')
  },

  submitRequest(payload: SubmitRequestPayload): Promise<LocalRequest> {
    return api.post<LocalRequest>('/api/harmonia/requests', payload)
  },

  getRequestStatus(localId: string): Promise<LocalRequest> {
    return api.get<LocalRequest>(`/api/harmonia/requests/${encodeURIComponent(localId)}`)
  },

  cancelRequest(localId: string, reason?: string): Promise<LocalRequest> {
    return api.post<LocalRequest>(
      `/api/harmonia/requests/${encodeURIComponent(localId)}/cancel`,
      reason ? { reason } : undefined,
    )
  },

  getStatus(): Promise<HarmoniaStatus> {
    return api.get<HarmoniaStatus>('/api/harmonia/status')
  },
}
