# Decisions

## 2026-03-26: ADR 0001 - Java Reference Boundary

### Decision

The Java codebase is designated as a **read-only behavioral oracle** for the Go rebuild duration.

### Rationale

1. **No new production logic** will be added to Java - all new features go to Go
2. **Java behavior is authoritative** - discrepancies are bugs in Go implementation
3. **Strangler artifacts frozen** - `compat/` package not extended, marked for removal before cutover

### Artifact Dispositions

| Artifact | Disposition | Reason |
|----------|-------------|--------|
| `CompatibilityEdge.java` | `reference-only` | Routing layer not needed for Go rebuild |
| `RoutingFlag.java` | `remove-before-cutover` | Feature flags add no value to Go implementation |
| `MusicFoldersService.java` | `preserve-for-fixtures` | Demonstrates expected response shape for getMusicFolders |
| `ShadowParityRunner.java.bak` | `reference-only` | Already archived; shadow testing pattern useful for Go tests |

### Verification Strategy

- XML responses validate against `subsonic-rest-api.xsd`
- Golden fixtures captured from Java responses
- Contract tests ported from `RestGoldenFixtureTest.java` patterns

### Rejected Alternatives

1. **Live Java/Go coexistence** - Plan explicitly states no production coexistence
2. **Extend Java strangler** - Chose Go rebuild instead of incremental Java modernization
3. **Fix Java bugs** - Would invalidate fixtures and make parity validation ambiguous

### Documents Created

- `subsonic-go/docs/reference-baseline.md` - Complete authoritative source inventory
- `subsonic-go/docs/adr/0001-java-reference-boundary.md` - Formal ADR

## 2026-03-26: Task 2 - Parity Bucket Classification

### Decision

Endpoints and UI surfaces are classified into four buckets: `v1-core`, `v1-late-wave`, `future`, and `dropped`.

### Rationale

The classification follows these heuristics:

| Bucket | Definition | Implementation Wave |
|--------|------------|---------------------|
| `v1-core` | Essential for any music server; blocking for initial cutover | Wave 3 (Tasks 9-11) |
| `v1-late-wave` | Important but non-blocking; auxiliary features | Wave 3-5 (Tasks 10, 15) |
| `future` | Post-v1 capability; niche use case | Post-v1 |
| `dropped` | Explicitly excluded per plan | Never |

### Classification Criteria

**v1-core includes:**
- All browse/search/stream/download endpoints
- User management, playlists, shares, bookmarks, ratings
- Cover art and avatar delivery
- Core admin/settings surfaces

**v1-late-wave includes:**
- Podcasts (auxiliary but popular)
- Internet radio stations
- Chat messages
- Lyrics (external service dependency)
- Last.fm integration (artist info, similar songs, top songs)
- Video player UI

**future includes:**
- `jukeboxControl` endpoint (requires local audio hardware, doesn't fit containerized model)
- Chromecast integration (requires additional SDK integration)

**dropped includes:**
- DLNA/UPnP service and settings
- Sonos service and settings
- WAP mobile interface (replaced by responsive design)
- Premium/license enforcement (obsolete for open-source rebuild)

### Verification

- Every RESTController public method appears in feature-matrix.md
- Every JSP file appears in ui-matrix.md
- DLNA/UPnP and Sonos appear ONLY in dropped sections

### Documents Created

- `subsonic-go/docs/parity/feature-matrix.md` - 69 REST endpoints classified
- `subsonic-go/docs/parity/ui-matrix.md` - 74 JSP pages mapped

## 2026-03-26: Task 3 - Service Boundary Decisions

### Decision

Use three bounded services (core-app, media-service, worker) for v1.

### Rationale

Constrain deployables to avoid microservice sprawl while enabling independent scaling for different workload types.

### Service Ownership

| Service | Ownership | Dependencies |
|---------|-----------|--------------|
| core-app | Subsonic REST API, web UI, auth/user management, library queries | PostgreSQL (R/W), media-service (internal HTTP) |
| media-service | Streaming, downloads, cover art, transcoding, HLS | PostgreSQL (R/O), storage backends |
| worker | Scanning, indexing, cleanup | PostgreSQL (R/W), storage backends |

### Rejected Alternatives

1. **Microservice sprawl** (separate playlist-service, search-service, etc.) - too much operational complexity for v1
2. **Single monolith** - prevents independent scaling, CPU-intensive transcoding blocks API
3. **Database-per-service** - adds complexity, data consistency harder across services

### Consequences

- **Positive**: Clear ownership, independent scaling, simple 3-service topology
- **Negative**: Internal HTTP latency, requires versioned contracts

### Documents Created

- `subsonic-go/docs/adr/0002-service-boundaries.md` - Full ADR with communication patterns

## 2026-03-26: Task 4 - Runtime Topology Decisions

### Decision

Use Docker Compose for local development with four-service topology: core-app, media-service, worker, postgres.

### Rationale

1. **One command startup**: `docker compose up -d` starts the full stack
2. **Health checks for all services**: Each service exposes `/health` endpoint for container orchestration
3. **Hybrid storage configuration**: Support local/NAS mounts and S3-compatible providers

### Port Allocation

| Service | Port | Purpose |
|---------|------|---------|
| core-app | 8080 | External API and UI |
| media-service | 8081 | Internal streaming (core-app proxy) |
| worker | 8082 | Internal health only |
| postgres | 5432 | Database |

### Storage Configuration Pattern

- **Environment-first**: Configuration via environment variables
- **YAML optional**: Config files for complex setups (S3, multi-path)
- **Validation at startup**: Media paths validated immediately; invalid configs fail with actionable errors

### Documents Created

- `subsonic-go/docker-compose.yml` - Full stack definition
- `subsonic-go/Dockerfile.core-app` - API/UI server
- `subsonic-go/Dockerfile.media-service` - Streaming server (includes ffmpeg)
- `subsonic-go/Dockerfile.worker` - Background processor
- `subsonic-go/config/local.example.yaml` - Local/NAS configuration template
- `subsonic-go/config/s3.example.yaml` - S3-compatible storage template
- `subsonic-go/internal/config/config.go` - Configuration types and validation

## 2026-03-26: Task 5 Fix - Migration Framework Replacement

### Decision

Replace **goose** with **golang-migrate** as the database migration framework.

### Rationale

1. **Proven failure**: Goose v3's embedded filesystem integration has a structural bug with paired migration files
2. **Duplicate version error**: Runtime fails with `goose: duplicate version 1 detected: 000001_baseline_schema.up.sql / 000001_baseline_schema.down.sql`
3. **No workaround**: The issue is in goose's file parsing logic and cannot be fixed without renaming files or restructuring migrations
4. **golang-migrate advantage**: Properly supports paired `.up.sql` / `.down.sql` files via `io/fs` source driver

### Implementation

1. Replaced `github.com/pressly/goose/v3` with `github.com/golang-migrate/migrate/v4`
2. Updated `internal/db/db.go` to use `migrate.NewWithSourceInstance()` with `iofs` source
3. Preserved Pool API: `Migrate()`, `MigrateTo()`, `MigrateDown()`, `MigrationStatus()`, `HealthCheck()`
4. Migration files remain unchanged (still use `-- +goose Up/Down` annotations - golang-migrate ignores these)
5. Updated ADR 0003 to document framework change

### Files Modified

- `subsonic-go/go.mod` - Dependency change
- `subsonic-go/go.sum` - Updated checksums
- `subsonic-go/internal/db/db.go` - Migration framework implementation
- `subsonic-go/docs/adr/0003-postgres-schema.md` - Framework documentation

### Verification

- `go build ./...` passes
- `go test ./...` passes (pgx driver registration test)



### Decision

Implement a **standalone import CLI** (`cmd/import/main.go`) that handles fresh-server bootstrap with **restart-safe scanning**.

### Rationale

1. **Separate binary**: Bootstrap/import is deployment initialization, not a running service
2. **Restart-safe**: Must handle interruption without corruption, following Java's `lastScanned` pattern
3. **One-command setup**: `./import run` completes full initialization

### Bootstrap Sequence

```
1. Connect to PostgreSQL
2. Run migrations (goose Up)
3. Create default admin user (idempotent)
4. Create media folders from MEDIA_PATHS
5. Create default transcodings
6. Create default avatars
7. Scan media library (restart-safe)
8. Mark non-present files
9. Update genre statistics
```

### Restart-Safety Mechanism

| State | Mechanism |
|-------|-----------|
| Scan progress | `scan_jobs` table with `status`, `files_scanned` counters |
| File processing | Each file processed in transaction with idempotent `INSERT ... ON CONFLICT` |
| Non-present marking | Only happens after successful scan completion (not during) |
| Interrupted scans | Remain `running` in DB; next run detects and handles |

### CLI Commands

| Command | Purpose |
|---------|---------|
| `./import run` | Full bootstrap + scan (default) |
| `./import --bootstrap` | Bootstrap database only |
| `./import --scan` | Scan library only |
| `./import --status` | Check scan status |
| `./import --force --scan` | Force restart (cancel running scan) |

### Default Credentials

- Username: `admin`
- Password: `admin`
- **IMPORTANT**: Must change on first login

### Documents Created

- `subsonic-go/cmd/import/main.go` - Import CLI tool
- `subsonic-go/internal/importer/importer.go` - Bootstrap and import logic
- `subsonic-go/internal/importer/scanner.go` - Media file scanner with restart-safety
- `subsonic-go/docs/bootstrap.md` - Bootstrap runbook and usage guide

## 2026-03-26: Task 5 Final Fix - golang-migrate Replacement

### Decision

Replace **goose** with **golang-migrate** (github.com/golang-migrate/migrate/v4) as the database migration framework.

### Rationale

1. **Proven failure**: Goose v3's embedded filesystem integration has a structural bug with paired migration files (`.up.sql` + `.down.sql`)
2. **Duplicate version error**: Runtime fails with `goose: duplicate version 1 detected`
3. **No workaround**: The issue is in goose's file parsing logic and cannot be fixed without restructuring migrations
4. **golang-migrate advantage**: Properly supports paired files via `io/fs` source driver with `github.com/golang-migrate/migrate/v4/source/iofs`

### Implementation

1. Replaced `github.com/pressly/goose/v3` with `github.com/golang-migrate/migrate/v4`
2. Rewrote `internal/db/db.go` to use golang-migrate API
3. Preserved Pool interface: `Migrate()`, `MigrateTo()`, `MigrateDown()`, `MigrationStatus()`, `HealthCheck()`
4. Uses `iofs.New()` with embedded `dbmigrations.FS` for migration source

### Version Tracking Difference

| Framework | Version Table | Schema |
|-----------|---------------|--------|
| goose | `goose_db_version` | `(id, version_id, is_applied, tstamp)` |
| golang-migrate | `schema_migrations` | `(version, dirty)` |

### Files Modified

- `subsonic-go/go.mod` - Replaced goose with golang-migrate v4.18.2
- `subsonic-go/go.sum` - Updated checksums
- `subsonic-go/internal/db/db.go` - Rewrote migration logic
- `subsonic-go/docs/adr/0003-postgres-schema.md` - Updated framework documentation

### Verification

- `go build ./...` passes
- `go test ./...` passes (pgx driver registration test)

## Decision 2026-03-27: Worker Scheduled Scan Convention

**Context**: Worker needs to support both periodic scans and on-demand scans while preventing concurrent scan conflicts.

**Decision**:
1. Periodic scans use **incremental** mode (checks file modification times)
2. Initial startup scan uses **full** mode (configurable via `full_scan_on_start`)
3. Before each scheduled scan, check `jobManager.GetScanStatus()` to skip if already running
4. Scan interval defaults to 5 minutes (configurable via `SCAN_INTERVAL`)
5. Old scan job records are cleaned up after 30 days

**Rationale**:
- Incremental scans minimize I/O for scheduled checks
- Full scan on startup ensures clean state after deployment
- Concurrent scan prevention avoids database lock contention
- Regular cleanup prevents scan_jobs table from growing unbounded

**Files**:
- `subsonic-go/internal/worker/scan/` - Scanner implementation
- `subsonic-go/internal/worker/jobs/` - Job state management
- `subsonic-go/cmd/worker/main.go` - Scheduler orchestration

## Decision 2026-03-27: Internal Auth Context Contract (Task 12)

**Context**: media-service needs to serve media files but should NOT duplicate authentication logic from core-app.

**Decision**:
Use internal HTTP headers to pass auth context from core-app to media-service:

| Header | Purpose | Example |
|--------|---------|---------|
| `X-Subsonic-Username` | Authenticated username | `admin` |
| `X-Subsonic-Client` | Client identifier | `DSub` |
| `X-Request-ID` | Request tracing | `abc123` |

**Auth Flow**:
1. External client calls core-app with `?u=user&p=pass&v=1.13&c=DSub`
2. core-app validates credentials against database
3. core-app calls media-service via internal HTTP with auth context headers
4. media-service extracts headers via `authctx.Middleware` and trusts them

**Rationale**:
- **Single source of truth**: Auth validation only in core-app
- **Stateless media-service**: No session/database dependency for streaming
- **Audit trail**: Username logged with each media-service request
- **Matches Java pattern**: core-app proxies to media-service

**Contract Location**:
- Header constants: `internal/contracts/media.go`
- Middleware: `internal/mediaservice/authctx/authctx.go`
- Client injection: `internal/httpclient/media/client.go`

**Files Created**:
- `subsonic-go/internal/contracts/media.go` - Request/response types, error codes
- `subsonic-go/internal/httpclient/media/client.go` - HTTP client for media-service
- `subsonic-go/internal/mediaservice/authctx/authctx.go` - Auth context middleware
- `subsonic-go/internal/mediaservice/http/range.go` - Range request utilities
- `subsonic-go/internal/mediaservice/http/stream.go` - Stream/Download handlers
- `subsonic-go/internal/mediaservice/http/coverart.go` - Cover art handler

## Decision 2026-03-27: Media Service HTTP Endpoints (Task 12)

**Context**: media-service needs to expose internal endpoints for streaming, downloads, and cover art.

**Decision**:
Internal endpoints use `/internal/` prefix with query parameters:

| Endpoint | Purpose | Parameters |
|----------|---------|------------|
| `/internal/stream` | Stream media file | `id`, `offsetSeconds` |
| `/internal/download` | Download media file | `id` |
| `/internal/coverArt` | Serve cover art | `id`, `type`, `size` |

**Rationale**:
- **Internal-only prefix**: `/internal/` makes it clear these are not external APIs
- **Simple query params**: Matches Subsonic API convention
- **No REST versioning**: Internal APIs can change without backward compatibility
- **Range support**: Stream endpoint handles `Range` header for seeking

**Response Patterns**:
- Stream: 200 (full) or 206 (partial), with `Accept-Ranges: bytes`
- Download: 200 with `Content-Disposition: attachment`
- CoverArt: 200 with image or SVG placeholder (never 404 for graceful UI)

---

## Task 13: Transcoding, HLS, and Video Parity

**Date**: 2026-03-27

**Decision**: Implement transcode orchestration with separate HLS and Video handlers

### Package Structure

```
internal/mediaservice/
├── transcode/
│   ├── transcode.go      # Orchestrator, Config, Job, error types
│   └── transcode_test.go # Comprehensive tests including error cases
├── hls/
│   ├── hls.go            # PlaylistHandler, SegmentHandler
│   └── hls_test.go       # HTTP handler tests with mock lookup
└── video/
    ├── video.go          # StreamHandler, TranscodeHandler
    └── video_test.go     # HTTP handler tests
```

### Key Design Choices

1. **Transcoder Isolation**: Transcoder execution isolated in `transcode` package with `Job` struct managing lifecycle (Cancel, Wait, Stdout)

2. **Error Types**: Custom error types (`TranscoderNotFoundError`, `TranscoderStartError`, `ProfileNotFoundError`) with `errors.Is` support for clean error handling

3. **HLS M3U8 Generation**: 
   - Variant playlists for multiple bitrates (`#EXT-X-STREAM-INF`)
   - Normal playlists for single bitrate with segment URLs
   - 10-second segment duration matching Java

4. **Video Streaming**: Uses `StartHLSTranscode` internally for video transcoding (reuses HLS infrastructure)

5. **Transcode Profiles**: Built-in mp3 and raw profiles with extensible profile map

6. **Context Auth**: Uses `authctx.UsernameKey` string constant for context values, allowing simple test setup

### Test Strategy

- Mock `MediaLookup` interface for all HTTP handler tests
- Test error cases explicitly (missing ID, invalid ID, not found, method not allowed)
- Test helper functions (parseBitRate, parseIntParam, getMimeType, isFormatSupported)
- Use `errors.As` for custom error type assertions in tests

### Open Items

- [ ] Wire handlers into media-service startup (RegisterHLSHandlers, RegisterVideoHandlers)
- [ ] Integration test with real ffmpeg (optional, skipped for unit test isolation)

