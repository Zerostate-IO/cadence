# Subsonic Go Daily-Driver Roadmap

**Builds on**: the completed v1 modernization roadmap (see `docs/parity/` and `docs/reference-baseline.md`)  
**Provider**: Harmonia  
**Consumer/Client**: subsonic-go  
**Last updated**: 2026-04-17  

---

## Overview

This roadmap describes how subsonic-go evolves from a solid Subsonic API replacement into the daily-driver for a family music + audiobook household. It does not rewrite the v1 work. It adds request capabilities, audiobook foundations, playback quality, and offline groundwork on top of what already works.

The critical architectural decision: Harmonia is the provider of discovery, request fulfillment, and acquisition. subsonic-go is the consumer and family-facing surface. They communicate through a versioned REST contract, not shared code, not shared databases, not shared deployments.

### Provider/Consumer split

| Role | System |
|------|--------|
| Provider (owns discovery, wanted/request truth, fulfillment, quality, acquisition) | Harmonia |
| Consumer/client (owns family auth, request intake UX, request display, playback) | subsonic-go |

subsonic-go never queries third-party music sources directly. All external discovery flows through Harmonia. subsonic-go never drives fulfillment state transitions. It reads status from Harmonia and displays it.

### What this roadmap does NOT do

- No shared DB schema between subsonic-go and Harmonia.
- No shared code packages between repos.
- No merged Docker stack or co-deployment requirement.
- No family-facing UI in Harmonia. Harmonia stays admin-only.
- No assumption that Harmonia must be online for normal playback and browse flows.

---

## Integration Contract Reference

The canonical provider contract is owned and maintained by Harmonia:

```
/Users/legend/projects/harmonia/docs/contracts/subsonic-integration-v1.md
```

subsonic-go builds against the endpoints and state machine defined there. The contract is provider-owned: Harmonia defines the endpoint shapes, the auth model, and the request state machine. subsonic-go implements a client and local UX cache.

### Request state machine (Harmonia-owned, subsonic-go reads)

```
submitted -> pending_review -> approved -> fulfilling -> available
                                                     \-> failed
submitted -> pending_review -> failed
any active state -> cancelled
```

subsonic-go polls these states. It never writes them.

### Local request cache

subsonic-go stores a local request ledger for UX resilience when Harmonia is unavailable:

| Field | Purpose |
|-------|---------|
| local request id | Primary key |
| harmonia request id | Provider reference, returned on submission |
| requester user id | Family user who submitted |
| requested entity summary | Display string for cards/lists |
| last-known status | Synced from Harmonia on poll |
| last sync timestamp | Staleness detection |
| error message | If sync failed |

This is a UX cache, not the source of truth. If it disagrees with Harmonia, Harmonia wins.

---

## Tier 1: Request UX and External Discovery

**Goal**: Family users can search for music and audiobooks the library does not yet have, submit requests, and track status.

### Deliverables

1. **Requests page** (`/requests`) with nav entry in sidebar
2. **Search input** for external discovery via Harmonia
3. **Result cards** showing request status: `Request`, `Requested`, `Available`, `Retry`, `Cancel`
4. **Status tabs**: All, Requested, Review, Downloading, Available, Failed
5. **My Requests** list filtered to the logged-in family user
6. **Local availability overlay**: items already in the library show `Available` instead of `Request`
7. **Harmonia integration client** in the subsonic-go backend
8. **Graceful degradation**: when Harmonia is offline, browse/playback works normally, request features show "unavailable"

### Acceptance criteria

- Authenticated user can search external request candidates from `/requests`
- Result cards distinguish already-owned media from requestable media
- User can view only their own request history and current statuses
- Harmonia outage degrades the request feature without breaking playback/search already served locally

### Not in this tier

- Request approval workflow UI (that is Harmonia admin territory)
- Webhook push notifications from Harmonia (polling first)
- Audiobook-specific request fields

---

## Tier 2: Audiobook Foundations

**Goal**: subsonic-go can represent and play audiobooks as a first-class media type, not just albums with a different label.

### Deliverables

1. **Audiobook data model extensions**: narrator, series name, series position, chapter records/offsets
2. **Per-user audiobook progress**: survives chapter boundaries, survives file changes
3. **Audiobook browse classification**: separate from album-centric music UX
4. **DRM-free format scope**: M4B, MP3 (multi-file), FLAC. No AAX, no DRM handling.

### Acceptance criteria

- Schema and repository layer can represent chapter-aware audiobook progress
- Scanner/worker scope for audiobook metadata sources is documented and testable
- Audiobook browse/progress is tied to concrete user journeys

### Not in this tier

- DRM/AAX support
- Audiobook-specific request fields in the Harmonia contract
- Native mobile apps

---

## Tier 3: Playback Quality, Downloads, and OpenSubsonic Compatibility

**Goal**: Honest, explicit playback capabilities. Direct play when possible, quality-first transcoding when needed. Full OpenSubsonic compatibility as the outward API target, with a richer internal model kept separate.

### Playback decision model

Playback follows a strict priority order:

1. **Direct play first**. If the client can handle the source format natively, stream the file as-is. No unnecessary transcode step.
2. **Transcode only when needed**. If the client reports (or the server infers) that the source format is not playable, transcode to the highest quality format the client accepts.
3. **Prioritize quality**. When transcoding is required, produce the best output quality within the client's reported constraints (bitrate ceiling, supported codecs, container preferences). Never silently downshift to a lower quality than the client can handle.

### Codec capability matrix

| Format | Direct play | Transcode source | Transcode target | Notes |
|--------|-------------|-----------------|-----------------|-------|
| FLAC | Yes | Yes | No | Lossless, passthrough to capable clients |
| ALAC (M4A) | Yes | Yes | No | Lossless, passthrough to Apple clients |
| MP3 | Yes | Yes | Yes | Universal baseline; transcode target for widest compatibility |
| AAC (M4A) | Yes | Yes | Yes | Strong quality/bitrate ratio; preferred transcode target |
| Opus | Yes | Yes | Yes | Best quality/bitrate; transcode target for clients that support it |
| Vorbis (OGG) | Yes | Yes | Yes | Legacy Web-era format; supported but not preferred target |
| M4B (audiobook) | Yes | Yes | No | AAC-LC in M4B container; direct play for audiobook clients |
| WAV/AIFF | Yes | Yes | No | Uncompressed; direct play only, never a transcode target |
| WMA | No | Yes | Yes | Decode-only (via ffmpeg); transcode to AAC/Opus/MP3 on output |

**Transcode target selection order** (when transcoding is required):
1. Opus, if client supports it (best quality per bitrate)
2. AAC, if client supports it (strong compatibility)
3. MP3 (universal fallback)

### Browser downloads

- **Who can download**: any authenticated, authorized user. This is a library server permission, not a Harmonia concern.
- **What they get**: the original file at full quality. Downloads are not transcoded.
- **Separation from other features**:
  - Downloads are NOT part of Harmonia. Harmonia handles external discovery and acquisition, not local file serving.
  - Downloads are NOT the same as offline sync (Tier 4). Browser download is a one-shot file save. Offline sync is managed local caching with expiry and conflict resolution.
  - Downloads are NOT tied to the audiobook progress model. Downloading an M4B does not create or update audiobook progress state.

### OpenSubsonic compatibility

**Strategic target**: OpenSubsonic is the outward compatibility layer for subsonic-go. The goal is full compatibility with the OpenSubsonic specification, so that any OpenSubsonic client can connect and work correctly.

**Architecture boundary**: OpenSubsonic defines the wire protocol that external clients see. Internally, subsonic-go maintains a richer domain model (audiobook progress with chapter awareness, request/fulfillment state, series-first browse) that does not map 1:1 to Subsonic API shapes. The OpenSubsonic layer adapts the internal model to the wire format. This separation is intentional and preserves room for a future first-party API that exposes the full internal model without being constrained by Subsonic conventions.

#### Compatibility matrix

Extensions and capabilities are phased by implementation priority. "Current" means implemented or in active development. "Next" means planned for the near term. "Deferred" means acknowledged but not yet scheduled.

| Area | OpenSubsonic feature | Status | Notes |
|------|---------------------|--------|-------|
| **Core streaming** | `stream` with format/bitrate negotiation | Current | Direct play and transcode paths working |
| **Core streaming** | Range request handling (byte serving) | Current | Required for seek-in-stream |
| **Downloads** | `download` endpoint | Current | Full-quality original file, all authorized users |
| **Transcode hints** | `getTranscodeInfo` (client-side transcode hints) | Next | Let clients request specific transcode params |
| **Transcode hints** | Transcode configuration per player/profile | Next | Per-device quality preferences |
| **Playback quality** | `maxBitRate` and `format` parameters on stream | Current | Already supported in stream endpoint |
| **Playback quality** | Preferred bitrate/codec per user or client | Next | Persistent quality preferences |
| **Replay gain** | ReplayGain tags in song metadata | Next | Album/track gain values from scanner |
| **Replay gain** | ReplayGain-aware volume normalization on stream | Deferred | Server-side gain adjustment during transcode |
| **Now playing** | `getNowPlaying` with real-time status | Current | Already implemented |
| **Scrobbling** | `scrobble` submission | Current | Already implemented |
| **Song metadata** | `contentType`, `suffix`, `bitRate`, `duration` fields | Current | Core song response fields |
| **Song metadata** | `transcodedContentType`, `transcodedSuffix` | Next | Inform client what transcode output will be |
| **Song metadata** | `replayGain` fields on song object | Next | Requires scanner support for RG tags |
| **Cover art** | `getCoverArt` with size parameter | Current | Already implemented |
| **Browse structure** | ID3v2 browse (`getArtists`, `getAlbum`, `getSong`) | Current | Primary browse paths working |
| **Browse structure** | Music folder and index browse | Current | Legacy browse paths working |
| **Search** | `search2` and `search3` | Current | Structured search working |
| **Playlists** | Full CRUD on playlists | Current | Already implemented |
| **Play queue** | `savePlayQueue` / `getPlayQueue` | Current | Already implemented |
| **Bookmarks** | `createBookmark` / `getBookmarks` | Current | File-level position save |
| **Shares** | Public share link CRUD | Current | Already implemented |
| **User management** | User CRUD and password changes | Current | Already implemented |
| **Star/rating** | Star/unstar and setRating | Current | Already implemented |
| **Podcasts** | Podcast channel and episode management | Next | v1-late-wave in feature matrix |
| **Lyrics** | `getLyrics` | Deferred | External service dependency |
| **Internet radio** | `getInternetRadioStations` | Deferred | Low priority for daily-driver use |
| **Chat** | `getChatMessages` / `addChatMessage` | Deferred | Low priority for daily-driver use |
| **OpenSubsonic extensions** | Token-based auth (`getOpenSubsonicExtensions`) | Next | Modern auth flow for capable clients |
| **OpenSubsonic extensions** | `getSongLyrics` (structured lyrics) | Deferred | Depends on lyrics source |
| **OpenSubsonic extensions** | `getSongsByGenre` pagination | Next | OpenSubsonic pagination enhancements |
| **OpenSubsonic extensions** | `getAlbumList2` sort extensions | Deferred | New sort modes |
| **OpenSubsonic extensions** | `getSimilarSongs` via built-in similarity | Deferred | Needs similarity engine |
| **Reporting** | Listen counts and stats via `scrobble` | Current | Basic play counting working |
| **Reporting** | Per-user listening history | Next | Richer reporting surface |

### Acceptance criteria

- Playback decision model is explicit: direct play first, transcode only when needed, quality prioritized at each step
- Download permissions are unambiguous: all authorized users, full quality, independent of Harmonia
- Every codec in the matrix has a clear direct-play or transcode-only designation
- OpenSubsonic compatibility matrix enumerates each area with a concrete status (current/next/deferred), not vague "full support" claims
- The distinction between OpenSubsonic as outward layer and the richer internal model is stated explicitly
- No "full OpenSubsonic surface adoption is out of scope" language remains

### Not in this tier

- Offline sync or managed local caching (that is Tier 4)
- First-party API surface beyond the OpenSubsonic adapter (acknowledged as future possibility)
- Mobile app development
- Speculative codec support beyond the matrix above

---

## Tier 4: Offline and Mobile Caching Contract

**Goal**: Define how offline sync works as a subsonic-go concern, available to all authorized users, with explicit conflict handling for Harmonia-driven upgrades. This is a contract and behavior definition, not a commitment to native mobile app development.

### Ownership boundary

Offline sync is owned by subsonic-go. It does not belong to Harmonia.

Harmonia's role stops at acquisition: it discovers, approves, fulfills, and delivers media. Once a file lands in subsonic-go's library, any local caching, offline packaging, or client-side sync is subsonic-go's responsibility. Harmonia never knows whether a given track or audiobook is cached on a client device.

This means:

- subsonic-go decides what to cache, when to expire it, and how to resolve conflicts.
- Harmonia does not push cache invalidation events. subsonic-go detects staleness by comparing its library state against what clients have cached.
- The offline sync contract is between subsonic-go and its clients (OpenSubsonic clients, first-party apps if they ever exist). Harmonia is not a party to it.

### Browser download vs. managed offline sync

These are two separate features with different semantics. Tier 3 owns browser downloads. This tier owns managed offline sync.

| Aspect | Browser download (Tier 3) | Managed offline sync (Tier 4) |
|--------|---------------------------|-------------------------------|
| Action | One-shot file save to disk | Manifested, tracked, resumable cache |
| State | No server-side tracking after file is served | Server maintains a sync manifest per user |
| Quality | Original file, full quality | Original file, full quality |
| Resume | None. You get the file, end of story | Partial downloads resume where they left off |
| Expiry | None. The file is yours | Cached items can be expired or replaced |
| Conflict | No conflict model | Stale cached copies detected and handled |
| Eligibility | All authorized users | All authorized users |
| Progress | No playback state involved | Resume position preserved for music and audiobooks |
| Harmonia | Not involved | Not involved |

### Offline sync eligibility

Any authenticated, authorized user can use managed offline sync. This is not an admin-only or first-party-only feature. It is a library server capability.

The offline sync contract should be designed so that OpenSubsonic clients can participate. This does not mean every OpenSubsonic client already supports offline sync perfectly. It means the contract is built with OpenSubsonic-facing support as a real target, not an afterthought reserved for some future first-party app.

Specifically:

- The sync manifest and cache management endpoints should be expressible through OpenSubsonic extension mechanisms where possible.
- Where the internal model is richer than OpenSubsonic can express (chapter-aware audiobook progress, for example), the OpenSubsonic adapter exposes the closest equivalent and the internal model retains full fidelity.
- First-party apps, if they ever exist, would use the same contract. There is no separate "native-only" sync path.

### Sync manifest

subsonic-go maintains a per-user sync manifest that tracks what each user has cached offline. This is server-side state, not just client-side bookkeeping.

| Field | Purpose |
|-------|---------|
| manifest entry id | Primary key |
| user id | Which user cached this item |
| media item id | Reference to the library track or audiobook |
| media type | Music or audiobook |
| cached at | When the cache entry was created |
| last validated at | When the cache was last confirmed current |
| file hash or size | For staleness detection after upgrades |
| status | Active, stale, or pending resync |

The manifest is the source of truth for what a client should have cached. Clients consult it on reconnect to detect drift.

### Resume semantics

Offline sync preserves playback position for both music and audiobooks.

**Audiobook resume**: Chapter-aware. The client stores the current chapter ID and position within that chapter. On reconnect, subsonic-go checks whether the audiobook's chapters have changed (new scan, replacement file from Harmonia). If the chapter structure is unchanged, the resume position is preserved exactly. If chapters have changed, subsonic-go attempts to map the old position to the new chapter structure. If mapping fails, the user is prompted to pick a resume point.

**Music resume**: Track-level. The client stores the track ID and position in milliseconds. On reconnect, subsonic-go checks whether the track is still valid (same file, not replaced by an upgrade). If the track has been replaced, the cached copy is marked stale (see conflict policy below). If the track is unchanged, the resume position is preserved.

For both media types, resume state syncs to the server on reconnect. The server does not need to be online for local resume to work; it only needs to sync when connectivity returns.

### Stale cached copy and upgrade conflict policy

When Harmonia acquires a better version of something a user has cached offline, the cached copy becomes stale. subsonic-go detects this on the next sync cycle by comparing the library item's current file hash or size against what the manifest records.

**Conflict resolution: mark stale and prompt/resync automatically when possible.**

The exact behavior:

1. **Detection**: On sync, if the library item's file has changed (different hash, different size, or the item was re-imported), the manifest entry is marked `stale`.
2. **Automatic resync when possible**: If the client is connected and the new file is available, subsonic-go pushes the replacement to the client automatically. The user does not need to manually request the update. The old cached copy is replaced.
3. **Prompt when automatic is not possible**: If the client is offline or the file is large enough that automatic replacement would be disruptive (cellular connection, storage pressure), the user sees a prompt: "A newer version of [item] is available. Update now?" The stale copy remains playable until the user accepts or dismisses the prompt.
4. **Stale copies remain playable**: A stale cached copy is never deleted without user action or successful replacement. Being stale means "a better version exists," not "this copy is broken."
5. **Resume position preservation**: If the replacement file is the same work (same audiobook, same track) at higher quality, resume position is preserved or remapped. If the replacement is a fundamentally different edition (different audiobook narrator, different mastering), resume position may not map cleanly and the user is prompted.

This policy applies uniformly. It does not matter whether the upgrade came from Harmonia acquisition, a re-scan of the library, or a manual file replacement. The conflict model is the same.

### What this tier does NOT include

- **Native mobile apps.** The contract is defined so mobile clients can use it, but no native app is being built as part of this tier.
- **Harmonia responsibility for caching.** Harmonia never knows about client-side cache state. It provides files. subsonic-go manages what happens after.
- **Webhook push from Harmonia.** subsonic-go detects staleness through its own library state, not through Harmonia notifications.
- **Guaranteed OpenSubsonic client support.** The contract targets OpenSubsonic clients, but actual client support depends on individual client implementations. subsonic-go should expose what it can through OpenSubsonic mechanisms and accept that not every client will use every feature.
- **Per-user storage quotas or bandwidth controls.** These can be added later, but the initial contract does not define them.
- **DRM or encrypted cache.** Cached files are stored as-is. DRM handling is out of scope for the entire roadmap.

### Acceptance criteria

- Roadmap distinguishes offline sync from browser downloads with a clear comparison table
- Stale-upgrade conflict behavior is explicitly defined (detect, auto-resync when possible, prompt when not, never delete without action)
- Audiobook chapter-aware resume and music track-level resume both appear in the offline contract
- Harmonia is not made responsible for client caching or cache invalidation
- Offline sync eligibility is defined for all authorized users, not just admins or first-party clients
- OpenSubsonic-facing support is stated as a design target, not a guarantee about client behavior
- No implication that native mobile apps exist or are being built

---

## Tier Boundary Matrix

Each tier owns a distinct capability surface. No two tiers share ownership of the same concern.

| Concern | Owning tier | Notes |
|---------|-------------|-------|
| External discovery search UI | Tier 1 | Renders Harmonia search results |
| Request submission and status display | Tier 1 | UX cache, polling, status badges |
| Harmonia integration client (HTTP) | Tier 1 | Transport layer for provider communication |
| Audiobook data model and chapter progress | Tier 2 | Dedicated tables, not album overloading |
| Audiobook browse classification | Tier 2 | Separate from album-centric music UX |
| Playback decision model (direct play, transcode) | Tier 3 | Codec matrix, quality-first policy |
| Browser downloads (one-shot file save) | Tier 3 | Original quality, all authorized users |
| OpenSubsonic wire protocol adapter | Tier 3 | Outward compatibility layer only |
| Managed offline sync and sync manifest | Tier 4 | Server-tracked cache per user |
| Stale-upgrade conflict resolution | Tier 4 | Detect, auto-resync or prompt, never silent delete |
| Offline resume (music and audiobook) | Tier 4 | Chapter-aware for audiobooks, track-level for music |

No tier may reach into another tier's primary concern. Tier 1 provides the transport for talking to Harmonia, but Tier 4's offline sync never uses that transport for anything other than checking whether a requested item has landed in the library.

### Ownership separation between repos

| Concern | Harmonia owns | subsonic-go owns |
|---------|--------------|-----------------|
| Provider health and version | Yes (serves `/integration/v1/health`) | No (consumes health to decide feature availability) |
| External discovery results | Yes (searches external sources) | No (renders results only) |
| Request state machine | Yes (all transitions) | No (reads states, never mutates) |
| Wanted item lifecycle | Yes (acquisition, quality policy) | No (displays outcomes only) |
| Family auth and sessions | No | Yes (opaque `external_user_id` sent to Harmonia) |
| Playback and library browse | No | Yes (no Harmonia dependency for normal ops) |
| Offline/mobile cache semantics | No | Yes (Harmonia is not a party to sync manifests) |
| Browser downloads | No | Yes (local file serving, no Harmonia involvement) |
| Audiobook progress tracking | No | Yes (chapter-aware, survives file changes) |

---

## Cross-Repo Acceptance Loops

These three journeys describe the end-to-end flow across both repos. Each names concrete endpoints, state transitions, and verification points. They are written so a future engineer can turn them into automated integration tests without interpreting vague prose.

### Journey 1: Family User Request

A family user discovers and requests an item not yet in the library.

| Step | Actor | Action | Verification point |
|------|-------|--------|-------------------|
| 1 | Family user | Opens `/requests` in subsonic-go | Page loads with search input and empty My Requests list |
| 2 | Family user | Types "Dark Side of the Moon" in search | subsonic-go calls `GET /integration/v1/search?q=Dark+Side+of+the+Moon&type=album`. Results render as cards |
| 3 | subsonic-go backend | Checks `local_availability` on each result | Items already in library show "Available" badge, not "Request" button |
| 4 | Family user | Clicks "Request" on a result card | subsonic-go calls `POST /integration/v1/requests` with `item_type`, `provider_id`, `external_user_id`. Response is `201 Created` with `request_id` and `status: "submitted"` |
| 5 | subsonic-go backend | Stores local cache entry (request_id, provider_id, status, sync timestamp) | My Requests list updates to show the new request with "Requested" badge |
| 6 | Harmonia admin | Reviews and approves the request (admin action in Harmonia UI) | Request state transitions: `submitted` → `pending_review` → `approved` → `fulfilling` |
| 7 | subsonic-go backend | Next poll cycle calls `GET /integration/v1/requests/{request_id}` | Status is `fulfilling`. Local cache updates. UI shows "Downloading" badge |
| 8 | Harmonia | Acquisition completes, file lands in library directory | Request state transitions to `available`. Response includes `local_item_id` |
| 9 | subsonic-go backend | Poll detects `status: "available"` and `local_item_id` | Local cache updates. UI shows "Available" badge with link to item in library |
| 10 | Family user | Navigates to library, finds item via normal browse or search | Item plays normally through subsonic-go's playback path |

**Error paths covered**:
- Harmonia offline at step 2: search shows "Request feature unavailable". No impact on playback.
- Duplicate request at step 4: Harmonia returns `409 Conflict` with `duplicate_request` code. UI shows "Already requested" feedback.
- Acquisition fails at step 8: state goes to `failed` with `failure_reason`. UI shows "Failed" badge with retry option.

### Journey 2: Admin/Harmonia Fulfillment

An admin manages the lifecycle of a request through the Harmonia side.

| Step | Actor | Action | Verification point |
|------|-------|--------|-------------------|
| 1 | Harmonia startup | Integration surface initializes, `INTEGRATION_TOKEN` env var set | `GET /integration/v1/health` returns `{"status":"ok","version":"1.0.0"}` |
| 2 | subsonic-go startup | Calls `GET /integration/v1/health` | Checks `version` is semver-compatible (same major). Marks integration as available |
| 3 | Family user | Submits request via subsonic-go (triggers `POST /integration/v1/requests`) | Harmonia creates request in `submitted` state. Returns `request_id` |
| 4 | Harmonia admin | Views request in Harmonia admin UI | Request appears with item details, user ID, notes |
| 5 | Harmonia admin | Approves request and selects a source | Harmonia transitions: `submitted` → `pending_review` → `approved`. Internal wanted item enters acquisition pipeline |
| 6 | Harmonia | Acquisition pipeline runs (search sources, select best quality, download) | Wanted item state: `found` → `acquiring` → `acquired`. Integration request state: `approved` → `fulfilling` → `available` |
| 7 | Harmonia | File written to shared library directory | File appears on disk. Request response now includes `local_item_id` |
| 8 | subsonic-go scanner | Detects new file on next scan cycle | File is cataloged into library with metadata extraction |
| 9 | subsonic-go backend | Poll cycle calls `GET /integration/v1/requests/{request_id}` | Sees `status: "available"` and `local_item_id`. Local cache updates |
| 10 | Family user | Sees "Available" badge in My Requests | Clicking navigates to item in library. Item plays normally |

**Error paths covered**:
- No source found at step 6: wanted item goes to `failed`, integration request goes to `failed` with `failure_reason`.
- Download interrupted at step 6: Harmonia retries per its own retry policy. If retries exhaust, goes to `failed`.
- Admin rejects at step 5: request goes to `failed` instead of `approved`.

### Journey 3: Offline Stale-Upgrade

A user has cached an item offline. Harmonia acquires a better version. The cached copy becomes stale.

| Step | Actor | Action | Verification point |
|------|-------|--------|-------------------|
| 1 | Family user | Caches an album or audiobook for offline use via managed sync | Sync manifest entry created: `status: "active"`, `file_hash` recorded |
| 2 | Family user | Goes offline, plays cached item | Plays from local cache. No server interaction |
| 3 | Harmonia | Admin approves a higher-quality request for the same item | Better version acquired. File replaced in library directory |
| 4 | subsonic-go scanner | Detects file change (different hash, different size) | Library item updated with new file metadata |
| 5 | Family user | Comes back online | subsonic-go sync cycle runs |
| 6 | subsonic-go backend | Compares library item hash against sync manifest entry | Hash mismatch detected. Manifest entry marked `stale` |
| 7a | subsonic-go backend | Connected, Wi-Fi, sufficient storage: automatic resync | New file pushed to client. Old cached copy replaced. Manifest entry returns to `active`. Resume position preserved if same work |
| 7b | subsonic-go backend | Cellular or storage-constrained: prompt user | User sees: "A newer version of [item] is available. Update now?" Stale copy remains playable until user chooses |
| 7c | subsonic-go backend | Audiobook with changed chapter structure: position mapping | If chapter IDs match, position preserved. If chapters changed, user prompted to pick a resume point |
| 8 | Family user | Plays the item | Plays from updated cache. Progress continues from preserved or remapped position |

**Error paths covered**:
- User dismisses the upgrade prompt at step 7b: stale copy remains playable. Prompt may recur on next sync cycle.
- Replacement is a fundamentally different edition (different narrator): resume position cannot be mapped. User is prompted to pick a starting point.
- Library item deleted entirely (not just upgraded): manifest entry marked stale, user notified that the item is no longer available.

---

## Harmonia Outage Behavior

When Harmonia is unavailable:

| Feature | Behavior |
|---------|----------|
| Local library browse | Works normally |
| Playback/streaming | Works normally |
| External request search | Shows "Request feature unavailable" |
| Request status display | Shows last-known cached status with stale indicator |
| Request submission | Queued locally with retry, or rejected with clear error |

Normal subsonic-go operation never depends on Harmonia being online.

---

## Future-Only Items (Explicitly Not Committed)

These items are acknowledged ideas that are **not part of any current tier** and **not scheduled for implementation**. They appear here to prevent scope creep and to give future planning a starting point. None of these should appear in acceptance criteria, test plans, or implementation work without an explicit planning decision to promote them.

| Future-only item | What it would mean | Why it is deferred |
|-----------------|-------------------|-------------------|
| Recommendations engine | Suggest music/audiobooks based on listening history | Requires listening analytics infrastructure that does not exist yet |
| Webhook push notifications | Harmonia pushes status changes instead of subsonic-go polling | Adds coupling. Polling works. Push can be added as a non-breaking enhancement later |
| SSO between subsonic-go and Harmonia admin | Shared auth session across both services | Harmonia is admin-only. Family users never authenticate against it. SSO would blur this boundary |
| AirPlay 2 / casting strategy | Stream from subsonic-go to AirPlay receivers | Requires native app or dedicated casting service. Not a server-side concern |
| Native mobile apps | iOS/Android apps with first-party UX | Large scope. OpenSubsonic client ecosystem exists. First-party apps would need their own roadmap |
| DRM/AAX handling | Support for Audible AAX and other DRM formats | Legal and technical complexity. DRM-free scope (M4B, MP3, FLAC) is sufficient for daily-driver use |
| Unified public API | Single API surface spanning both Harmonia and subsonic-go | The two systems have different ownership domains. A unified API would couple their versioning lifecycles |

**How to read this table**: if a feature is listed here, it is **not happening in this roadmap**. Do not reference it in tier acceptance criteria. Do not add "hooks" or "extension points" for it in current implementation. When the time comes to promote one of these, the planning process starts by removing it from this table and adding it to a tier.

---

## References

- Harmonia integration contract: `/Users/legend/projects/harmonia/docs/contracts/subsonic-integration-v1.md`
- Harmonia AGENTS.md: Integration Contract section
- subsonic-go v1 modernization: `docs/parity/` and `docs/reference-baseline.md`
- subsonic-go release runbook: `docs/release/RUNBOOK.md`
- Execution plan: `.sisyphus/plans/subsonic-harmonia-daily-driver-roadmap.md`
