import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import RequestsPage from '@/pages/RequestsPage'
import * as harmoniaApiModule from '@/lib/harmonia-api'

const mockHarmoniaApi = vi.mocked(harmoniaApiModule.harmoniaApi)

vi.mock('@/lib/harmonia-api', () => ({
  harmoniaApi: {
    search: vi.fn(),
    listMyRequests: vi.fn(),
    submitRequest: vi.fn(),
    cancelRequest: vi.fn(),
    getRequestStatus: vi.fn(),
    getStatus: vi.fn(),
  },
}))

function renderRequestsPage() {
  return render(
    <MemoryRouter initialEntries={['/requests']}>
      <Routes>
        <Route path="/requests" element={<RequestsPage />} />
      </Routes>
    </MemoryRouter>,
  )
}

const makeRequest = (overrides: Partial<harmoniaApiModule.LocalRequest> = {}) => ({
  local_id: 'loc_1',
  harmonia_request_id: 'req_1',
  requester_user_id: 'dad',
  provider_id: 'mbid_1',
  item_type: 'album' as const,
  entity_summary: 'Pink Floyd - The Wall',
  last_known_status: 'submitted' as const,
  last_sync_time: new Date().toISOString(),
  error_message: '',
  created_at: new Date().toISOString(),
  ...overrides,
})

describe('RequestsPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockHarmoniaApi.listMyRequests.mockResolvedValue({ requests: [] })
  })

  describe('rendering', () => {
    it('renders the page title and search input', async () => {
      renderRequestsPage()

      expect(screen.getByText('Requests')).toBeInTheDocument()
      expect(screen.getByPlaceholderText('Find music or audiobooks to request')).toBeInTheDocument()
      expect(screen.getByRole('button', { name: /search/i })).toBeInTheDocument()

      await waitFor(() => {
        expect(mockHarmoniaApi.listMyRequests).toHaveBeenCalledOnce()
      })
    })

    it('renders the My Requests section', async () => {
      renderRequestsPage()

      expect(screen.getByText('My Requests')).toBeInTheDocument()

      await waitFor(() => {
        expect(screen.getByText(/you haven't made any requests yet/i)).toBeInTheDocument()
      })
    })

    it('loads and displays existing requests', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: 'fulfilling' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Pink Floyd - The Wall')).toBeInTheDocument()
      })
    })
  })

  describe('family-facing status labels', () => {
    it.each([
      ['submitted', 'Requested'],
      ['pending_review', 'Review'],
      ['cancelled', 'Cancelled'],
    ] as const)('shows "%s" status as "%s"', async (backendStatus, displayLabel) => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: backendStatus })],
      })

      renderRequestsPage()

      await waitFor(() => {
        const badges = screen.getAllByText(displayLabel)
        expect(badges.length).toBeGreaterThanOrEqual(1)
      })
    })

    it('shows "approved" status as "Downloading"', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: 'approved' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getAllByText('Downloading').length).toBeGreaterThanOrEqual(1)
      })
    })

    it('shows "fulfilling" status as "Downloading"', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: 'fulfilling' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getAllByText('Downloading').length).toBeGreaterThanOrEqual(1)
      })
    })

    it('shows "available" status as "Available"', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: 'available' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getAllByText('Available').length).toBeGreaterThanOrEqual(1)
      })
    })

    it('shows "failed" status as "Failed"', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: 'failed' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getAllByText('Failed').length).toBeGreaterThanOrEqual(1)
      })
    })
  })

  describe('search', () => {
    it('disables search button when query is too short', async () => {
      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      const button = screen.getByRole('button', { name: /search/i })

      await userEvent.type(input, 'a')
      expect(button).toBeDisabled()

      await userEvent.type(input, 'b')
      expect(button).not.toBeDisabled()
    })

    it('shows search results on successful search', async () => {
      mockHarmoniaApi.search.mockResolvedValue({
        items: [
          { provider_id: 'mbid_album1', item_type: 'album', title: 'Dark Side of the Moon', artist: 'Pink Floyd', year: 1973 },
          { provider_id: 'mbid_track1', item_type: 'track', title: 'Bohemian Rhapsody', artist: 'Queen' },
        ],
        total: 2,
        cursor: '',
        has_more: false,
      })

      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'pink floyd')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText('Dark Side of the Moon')).toBeInTheDocument()
        expect(screen.getByText('Bohemian Rhapsody')).toBeInTheDocument()
      })
    })

    it('shows "no results" when search returns empty', async () => {
      mockHarmoniaApi.search.mockResolvedValue({
        items: [],
        total: 0,
        cursor: '',
        has_more: false,
      })

      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'xyznonexistent')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText(/no results found/i)).toBeInTheDocument()
      })
    })

    it('displays error on search failure', async () => {
      mockHarmoniaApi.search.mockRejectedValue(new Error('Network error'))

      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'test query')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText('Network error')).toBeInTheDocument()
      })
    })

    it('shows Load More button when has_more is true', async () => {
      mockHarmoniaApi.search.mockResolvedValue({
        items: [{ provider_id: 'mbid_1', item_type: 'album', title: 'First Album' }],
        total: 10,
        cursor: 'page2',
        has_more: true,
      })

      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'album')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText('Load More')).toBeInTheDocument()
      })
    })
  })

  describe('local availability overlay', () => {
    it('shows "Available" badge for locally available items', async () => {
      mockHarmoniaApi.search.mockResolvedValue({
        items: [{
          provider_id: 'mbid_local1',
          item_type: 'album',
          title: 'Already Owned Album',
          local_availability: { available_locally: true, match_type: 'exact', local_item_id: 'local_123' },
        }],
        total: 1,
        cursor: '',
        has_more: false,
      })

      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'owned')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText('Available')).toBeInTheDocument()
      })
    })

    it('does not show "In Your Library" text', async () => {
      mockHarmoniaApi.search.mockResolvedValue({
        items: [{
          provider_id: 'mbid_local2',
          item_type: 'album',
          title: 'Another Owned Album',
          local_availability: { available_locally: true, match_type: 'exact', local_item_id: 'local_456' },
        }],
        total: 1,
        cursor: '',
        has_more: false,
      })

      renderRequestsPage()

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'another')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText('Another Owned Album')).toBeInTheDocument()
      })

      expect(screen.queryByText('In Your Library')).not.toBeInTheDocument()
    })
  })

  describe('request submission', () => {
    it('submits a request and shows feedback', async () => {
      const submittedRequest = makeRequest({
        local_id: 'loc_new',
        provider_id: 'mbid_new1',
        entity_summary: 'New Artist - New Album',
        last_known_status: 'submitted',
      })

      mockHarmoniaApi.listMyRequests
        .mockResolvedValueOnce({ requests: [] })
        .mockResolvedValueOnce({ requests: [submittedRequest] })

      mockHarmoniaApi.search.mockResolvedValue({
        items: [{ provider_id: 'mbid_new1', item_type: 'album', title: 'New Album', artist: 'New Artist' }],
        total: 1,
        cursor: '',
        has_more: false,
      })

      mockHarmoniaApi.submitRequest.mockResolvedValue(submittedRequest)

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText(/you haven't made any requests yet/i)).toBeInTheDocument()
      })

      const input = screen.getByPlaceholderText('Find music or audiobooks to request')
      await userEvent.type(input, 'new album')
      await userEvent.click(screen.getByRole('button', { name: /search/i }))

      await waitFor(() => {
        expect(screen.getByText('New Album')).toBeInTheDocument()
      })

      const requestBtn = screen.getByRole('button', { name: 'Request' })
      await userEvent.click(requestBtn)

      await waitFor(() => {
        expect(mockHarmoniaApi.submitRequest).toHaveBeenCalledWith({
          item_type: 'album',
          provider_id: 'mbid_new1',
        })
      })

      await waitFor(() => {
        expect(screen.getByText('Request submitted!')).toBeInTheDocument()
      })
    })
  })

  describe('cancel request', () => {
    it('shows cancel button for active requests and can cancel', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ local_id: 'loc_cancel', provider_id: 'mbid_cancel', entity_summary: 'Some Track', item_type: 'track', last_known_status: 'submitted' })],
      })

      mockHarmoniaApi.cancelRequest.mockResolvedValue(
        makeRequest({ local_id: 'loc_cancel', last_known_status: 'cancelled' }),
      )

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Some Track')).toBeInTheDocument()
      })

      const cancelBtn = screen.getByRole('button', { name: 'Cancel' })
      await userEvent.click(cancelBtn)

      await waitFor(() => {
        expect(mockHarmoniaApi.cancelRequest).toHaveBeenCalledWith('loc_cancel')
      })
    })

    it('does not show cancel button for terminal status requests', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ entity_summary: 'Done Album', last_known_status: 'available' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Done Album')).toBeInTheDocument()
        expect(screen.getAllByText('Available').length).toBeGreaterThanOrEqual(1)
      })

      expect(screen.queryByRole('button', { name: 'Cancel' })).not.toBeInTheDocument()
    })
  })

  describe('retry action', () => {
    it('shows Retry button for failed requests', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ local_id: 'loc_fail', entity_summary: 'Failed Album', last_known_status: 'failed' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Failed Album')).toBeInTheDocument()
        expect(screen.getAllByText('Failed').length).toBeGreaterThanOrEqual(1)
        expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument()
      })
    })

    it('does not show Retry for non-failed requests', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ entity_summary: 'Active Album', last_known_status: 'fulfilling' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Active Album')).toBeInTheDocument()
      })

      expect(screen.queryByRole('button', { name: 'Retry' })).not.toBeInTheDocument()
    })

    it('cancels the failed request and resubmits on retry', async () => {
      const failedReq = makeRequest({
        local_id: 'loc_retry',
        provider_id: 'mbid_retry',
        item_type: 'track',
        entity_summary: 'Retry Track',
        last_known_status: 'failed',
      })

      const retriedReq = makeRequest({
        local_id: 'loc_retry',
        provider_id: 'mbid_retry',
        last_known_status: 'submitted',
      })

      mockHarmoniaApi.listMyRequests
        .mockResolvedValueOnce({ requests: [failedReq] })
        .mockResolvedValueOnce({ requests: [retriedReq] })

      mockHarmoniaApi.cancelRequest.mockResolvedValue(
        makeRequest({ local_id: 'loc_retry', last_known_status: 'cancelled' }),
      )
      mockHarmoniaApi.submitRequest.mockResolvedValue(retriedReq)

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument()
      })

      await userEvent.click(screen.getByRole('button', { name: 'Retry' }))

      await waitFor(() => {
        expect(mockHarmoniaApi.cancelRequest).toHaveBeenCalledWith('loc_retry')
        expect(mockHarmoniaApi.submitRequest).toHaveBeenCalledWith({
          item_type: 'track',
          provider_id: 'mbid_retry',
        })
      })

      await waitFor(() => {
        expect(screen.getByText('Retry submitted!')).toBeInTheDocument()
      })
    })
  })

  describe('status filter tabs', () => {
    it('does not render tabs when request list is empty', async () => {
      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText(/you haven't made any requests yet/i)).toBeInTheDocument()
      })

      expect(screen.queryByRole('tablist')).not.toBeInTheDocument()
    })

    it('renders all six tabs when requests exist', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ last_known_status: 'submitted' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByRole('tab', { name: 'All' })).toBeInTheDocument()
        expect(screen.getByRole('tab', { name: 'Requested' })).toBeInTheDocument()
        expect(screen.getByRole('tab', { name: 'Review' })).toBeInTheDocument()
        expect(screen.getByRole('tab', { name: 'Downloading' })).toBeInTheDocument()
        expect(screen.getByRole('tab', { name: 'Available' })).toBeInTheDocument()
        expect(screen.getByRole('tab', { name: 'Failed' })).toBeInTheDocument()
      })
    })

    it('shows all requests when "All" tab is active (default)', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [
          makeRequest({ local_id: 'loc_1', entity_summary: 'First', last_known_status: 'submitted' }),
          makeRequest({ local_id: 'loc_2', entity_summary: 'Second', last_known_status: 'fulfilling' }),
          makeRequest({ local_id: 'loc_3', entity_summary: 'Third', last_known_status: 'available' }),
        ],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('First')).toBeInTheDocument()
        expect(screen.getByText('Second')).toBeInTheDocument()
        expect(screen.getByText('Third')).toBeInTheDocument()
      })
    })

    it('filters to only submitted when "Requested" tab is clicked', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [
          makeRequest({ local_id: 'loc_1', entity_summary: 'Submitted One', last_known_status: 'submitted' }),
          makeRequest({ local_id: 'loc_2', entity_summary: 'Fulfilling One', last_known_status: 'fulfilling' }),
          makeRequest({ local_id: 'loc_3', entity_summary: 'Available One', last_known_status: 'available' }),
        ],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Submitted One')).toBeInTheDocument()
      })

      await userEvent.click(screen.getByRole('tab', { name: 'Requested' }))

      await waitFor(() => {
        expect(screen.getByText('Submitted One')).toBeInTheDocument()
        expect(screen.queryByText('Fulfilling One')).not.toBeInTheDocument()
        expect(screen.queryByText('Available One')).not.toBeInTheDocument()
      })
    })

    it('filters to only fulfilling/approved when "Downloading" tab is clicked', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [
          makeRequest({ local_id: 'loc_1', entity_summary: 'Submitted', last_known_status: 'submitted' }),
          makeRequest({ local_id: 'loc_2', entity_summary: 'Fulfilling', last_known_status: 'fulfilling' }),
          makeRequest({ local_id: 'loc_3', entity_summary: 'Approved', last_known_status: 'approved' }),
        ],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Fulfilling')).toBeInTheDocument()
      })

      await userEvent.click(screen.getByRole('tab', { name: 'Downloading' }))

      await waitFor(() => {
        expect(screen.queryByText('Submitted')).not.toBeInTheDocument()
        expect(screen.getByText('Fulfilling')).toBeInTheDocument()
        expect(screen.getByText('Approved')).toBeInTheDocument()
      })
    })

    it('filters to only pending_review when "Review" tab is clicked', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [
          makeRequest({ local_id: 'loc_1', entity_summary: 'In Review', last_known_status: 'pending_review' }),
          makeRequest({ local_id: 'loc_2', entity_summary: 'Submitted', last_known_status: 'submitted' }),
        ],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('In Review')).toBeInTheDocument()
      })

      await userEvent.click(screen.getByRole('tab', { name: 'Review' }))

      await waitFor(() => {
        expect(screen.getByText('In Review')).toBeInTheDocument()
        expect(screen.queryByText('Submitted')).not.toBeInTheDocument()
      })
    })

    it('filters to only failed when "Failed" tab is clicked', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [
          makeRequest({ local_id: 'loc_1', entity_summary: 'Failed One', last_known_status: 'failed' }),
          makeRequest({ local_id: 'loc_2', entity_summary: 'Submitted One', last_known_status: 'submitted' }),
        ],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Failed One')).toBeInTheDocument()
      })

      await userEvent.click(screen.getByRole('tab', { name: 'Failed' }))

      await waitFor(() => {
        expect(screen.getByText('Failed One')).toBeInTheDocument()
        expect(screen.queryByText('Submitted One')).not.toBeInTheDocument()
      })
    })

    it('shows "no requests match" when filter yields empty', async () => {
      mockHarmoniaApi.listMyRequests.mockResolvedValue({
        requests: [makeRequest({ entity_summary: 'Only Submitted', last_known_status: 'submitted' })],
      })

      renderRequestsPage()

      await waitFor(() => {
        expect(screen.getByText('Only Submitted')).toBeInTheDocument()
      })

      await userEvent.click(screen.getByRole('tab', { name: 'Failed' }))

      await waitFor(() => {
        expect(screen.getByText(/no requests match this filter/i)).toBeInTheDocument()
      })
    })
  })

  describe('loading states', () => {
    it('shows loading text while fetching requests', () => {
      mockHarmoniaApi.listMyRequests.mockReturnValue(new Promise(() => {}))

      renderRequestsPage()

      expect(screen.getByText(/loading your requests/i)).toBeInTheDocument()
    })
  })
})
