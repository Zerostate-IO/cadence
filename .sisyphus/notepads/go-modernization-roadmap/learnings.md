# Learnings

## 2026-03-26: Task 1 - Reference Baseline Findings

### Authoritative Source Locations

All canonical Java sources are in `subsonic-main/`:

| Domain | File | Lines |
|--------|------|-------|
| REST API | `src/main/java/.../controller/RESTController.java` | ~2520 |
| Streaming | `src/main/java/.../controller/StreamController.java` | ~447 |
| Auth/Version | `src/main/java/.../security/RESTRequestParameterProcessingFilter.java` | ~223 |
| Contract Tests | `src/test/java/.../contract/RestGoldenFixtureTest.java` | ~324 |

XSD schema is in `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` (~588 lines, version 1.13.0).

Contract fixtures are in `subsonic-main/src/test/resources/contract-fixtures/rest/`:
- 7 golden fixtures: ping, getMusicFolders, getIndexes, getMusicDirectory, getGenres, getLicense, auth-failure

### Strangler Artifacts Classification

The `compat/` package contains a partial strangler fig implementation:

| Artifact | Location | Classification |
|----------|----------|----------------|
| `CompatibilityEdge.java` | `src/main/java/.../compat/` | reference-only |
| `RoutingFlag.java` | `src/main/java/.../compat/` | remove-before-cutover |
| `MusicFoldersService.java` | `src/main/java/.../compat/` | preserve-for-fixtures |
| `ShadowParityRunner.java.bak` | `src/test/java/.../compat/` | reference-only (already archived) |

### Key Behavioral Notes

1. **Auth Parameter Precedence**: `RESTRequestParameterProcessingFilter` validates in order: missing params → version mismatch → auth failure → license check
2. **Token Auth**: `t = md5(password + s)` where `s` is salt, `t` is token
3. **Password Encoding**: Can be plain text or hex-encoded with `enc:` prefix
4. **API Version**: 1.13.0 is the canonical version in both XSD and fixtures
5. **Error Codes**: Defined in `RESTController.ErrorCode` enum

### UI Surface

69 JSP files in `subsonic-main/src/main/webapp/WEB-INF/jsp/`. Key pages:
- `home.jsp`, `left.jsp` - Navigation
- `albumMain.jsp`, `artistMain.jsp` - Library browsing
- `playQueue.jsp`, `videoPlayer.jsp` - Playback
- `playlist.jsp` - Playlist management
- `search.jsp` - Search interface
- `userSettings.jsp`, `generalSettings.jsp`, `advancedSettings.jsp` - Admin/settings

## 2026-03-26: Task 2 - Parity Matrix Discoveries

### Non-Obvious Surface: StreamController Handles Multiple Modes

The `StreamController.java` is not just a simple file server. It handles **four distinct streaming modes** that must all be preserved in Go:

1. **Single-file streaming** (most common): Range requests, transcoding, HLS
2. **Podcast streaming**: Creates temporary play queue from playlist ID
3. **ShoutCast mode**: Adds ICY metadata headers when `icy-metadata: 1` header present
4. **Video transcoding**: Width/height selection, time offset, duration limits

The Sonos client ID detection (`SonosHelper.SUBSONIC_CLIENT_ID`) is used for Content-Type selection in stream responses. Since Sonos is dropped, this path should be removed in Go.

### Non-Obvious Surface: RESTController Has ID Mapping Layer

The `mapId()` method in RESTController handles legacy hex-encoded path IDs. Old clients may send `id` parameters like `666f6f2f626172` (hex-encoded paths) which must be decoded and resolved to internal media file IDs. The Go implementation must preserve this backward compatibility.

### WAP Interface is Substantial

The `wap/` JSP directory contains 8 mobile-optimized pages that represent a complete legacy WAP interface. These are dropped in favor of responsive design, but the API endpoints they call (same REST API) remain in scope.

## 2026-03-26: Task 3 - Go Workspace and Service Boundary Patterns

### Service Communication Pattern: Internal HTTP via Contracts

The Go services communicate via internal HTTP using typed contracts in `internal/contracts/`:
- core-app → media-service: Delegates streaming operations via HTTP client
- worker: No HTTP endpoints; communicates via PostgreSQL state tables
- Shared types live in `internal/domain/` for both services to import

### Package Layout Convention

Standard Go project layout with three entrypoints:
- `cmd/core-app/main.go` - API + UI server (port 8080)
- `cmd/media-service/main.go` - Streaming + transcoding (port 8081)
- `cmd/worker/main.go` - Background scanner (no HTTP)

Internal packages follow domain-driven boundaries:
- `internal/config/` - Shared configuration types
- `internal/domain/` - Core business entities (MediaFile, Artist, Album, User, etc.)
- `internal/storage/` - Storage backend abstraction (local, NAS, S3)
- `internal/httpclient/` - Internal service client (MediaServiceClient)
- `internal/contracts/` - Request/response types for internal HTTP
- `internal/testkit/` - Shared test utilities

### auth-context Flow for media-service

media-service does NOT validate credentials directly. Instead:
1. core-app validates auth (legacy params or web session)
2. core-app calls media-service with auth context in internal headers
3. media-service trusts internal calls from core-app

This avoids duplicating auth logic and keeps media-service stateless for streaming workloads.

## 2026-03-26: Task 4 - Container and Runtime Topology

### Worker Health Endpoint Convention

Even though the worker has no external HTTP endpoints, it exposes a minimal health check on port 8082 for Docker health checks. This follows the pattern that all long-running containers should have health endpoints for orchestration systems.

### Media Path Validation Pattern

The worker performs explicit media path validation on startup:
- Checks that configured media paths exist and are directories
- Returns actionable error messages with hints about volume mounts
- Fails fast with non-zero exit code rather than silently failing

### Storage Provider Abstraction

The configuration supports three storage providers:
- `local`: Direct filesystem access to mounted paths
- `nas`: Same as local but typically over network mounts
- `s3`: S3-compatible object storage (MinIO, AWS S3, Backblaze B2, etc.)

Each provider has specific validation: local/nas require accessible directory paths, s3 requires bucket and credentials.

## 2026-03-26: Task 8 - Auth/Version/Error Compatibility Core

### Subsonic API Version Compatibility Rules

The version check logic follows Subsonic protocol rules (matching Java RESTRequestParameterProcessingFilter):

1. **CLIENT_TOO_OLD (code 20)**: Only when `server.major > client.major` (e.g., server 2.x, client 1.x)
2. **SERVER_TOO_OLD (code 30)**: When `server.major < client.major` OR `server.minor < client.minor` (same major)
3. **Compatible**: Same major, client minor <= server minor

Key insight: A client with version 1.0.0 IS compatible with server 1.13.0 because they share the same major version. The Subsonic protocol maintains backward compatibility within major versions.

### Endpoint Normalization

REST endpoints use the `.view` suffix convention:
- `/rest/ping.view` → `ping`
- `/rest/getMusicFolders.view` → `getMusicFolders`

The `extractEndpoint()` function must strip both the `/rest/` prefix AND the `.view` suffix for skip-auth logic to work correctly.

### Auth Precedence (from Java RESTRequestParameterProcessingFilter)

The validation order must be preserved:
1. Missing required parameters (u, p/t+s, v, c) → code 10
2. Version mismatch → code 20 or 30
3. Authentication failure → code 40
4. License check → code 60 (always passes in open-source rebuild)



### Goose v3 Provider API Requires fs.Sub() for Embedded Migrations

Goose v3's `NewProvider()` requires a `fs.FS` directly rooted at the migrations directory. When using `embed.FS`, you cannot pass the embed with a `WithDir()` option. Instead, use `fs.Sub()` at init time:

```go
//go:embed all:migrations
var MigrationFS embed.FS

var migrationsFS fs.FS

func init() {
    var err error
    migrationsFS, err = fs.Sub(&MigrationFS, "migrations")
    if err != nil {
        panic(err)
    }
}

// Then use migrationsFS with NewProvider
provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrationsFS)
```

The `UpTo()` and `DownTo()` methods take `int64` directly, not a wrapped type like `goose.ToVersion(n)`.

### Legacy ID Translation Complexity

The legacy system uses hex-encoded path IDs for backward compatibility. The Go schema uses internal PostgreSQL auto-increment keys, requiring an API-layer translation layer that:

1. Accepts both integer IDs (new clients) and hex-encoded path IDs (legacy clients)
2. Maintains a path-to-ID lookup for legacy ID resolution
3. Translates internal IDs to external format in responses

This is documented in ADR 0003 under "ID Policy".

## 2026-03-26: Task 6 - Bootstrap and Import Restart-Safety Patterns

### Restart-Safe Scan Pattern: Last-Scanned Timestamp Comparison

The Java `MediaScannerService.java` uses a `lastScanned` timestamp that is passed through the entire scan. Files that exist are marked with this timestamp, and at the end, any file NOT marked with the current scan's timestamp is marked `is_present = false`. This pattern ensures:

1. **Interruption safety**: If interrupted mid-scan, no files are incorrectly marked as deleted
2. **Idempotent resume**: Re-running the scan starts fresh with a new timestamp
3. **Atomic deletion marking**: Only happens at the very end of successful scan

The Go implementation replicates this in `internal/importer/scanner.go` with `scanTime` passed to each file processor.

### Idempotent Upserts via ON CONFLICT

Bootstrap operations must be idempotent (re-runnable). Use PostgreSQL's `ON CONFLICT DO NOTHING` or `ON CONFLICT DO UPDATE` pattern:

```sql
INSERT INTO users (username, password_hash)
VALUES ('admin', $1)
ON CONFLICT (username) DO NOTHING
```

This allows `bootstrap` to be safely run multiple times without creating duplicate admin users, media folders, or transcodings.

### Scan Job Tracking via scan_jobs Table

The `scan_jobs` table provides visibility into scan progress:

| Field | Purpose |
|-------|---------|
| `status` | pending/running/complete/failed/cancelled |
| `files_scanned` | Running count for progress display |
| `files_added` | New files found |
| `files_updated` | Existing files with changes |
| `files_deleted` | Files marked not-present |
| `error_message` | Failure reason if any |

A new scan job is created with status `running`, updated during scan, and marked `complete` at the end. If a scan crashes, the job remains `running` until the next scan detects and handles it.

## 2026-03-27: Task 11 - Incremental Scan Change Detection

### Incremental Scan Uses File Modification Time + Last Scan Completion Time

The incremental scan pattern filters files based on modification time:
- Uses `last_scan_time` from the most recent `complete` scan job
- Only processes files where `info.ModTime().After(lastScanTime)`
- Directories are always scanned (to detect new files in unchanged directories)
- Skipped files are tracked in `stats.FilesSkipped`

This is different from a full scan which processes all files regardless of modification time. The incremental approach significantly reduces I/O for large libraries where only a few files changed.

### Corrupt File Handling: Skip and Continue

The scanner handles corrupt/unreadable files gracefully:
- Errors during `filepath.WalkDir` are caught and logged
- Permission errors skip the file with `return nil` (not `return err`)
- Processing errors in `processFile` are logged to `stats.Errors` array
- Scanner continues processing remaining files without crashing
- Error details include file path and error message for troubleshooting

This ensures a single corrupt media file doesn't prevent scanning the entire library.

## 2026-03-27: Task 12 - HTTP Range Request and Media Service Patterns

### HTTP Range Request Parsing Nuances

The Range header format `bytes=<start>-<end>` has three variants that must be handled:

| Format | Meaning | Example |
|--------|---------|---------|
| `bytes=0-1023` | First 1024 bytes | Standard range |
| `bytes=1024-` | From byte 1024 to end | Open-ended range |
| `bytes=-1024` | Last 1024 bytes | Suffix range |

**Suffix range calculation**: For file size N and suffix length S, the actual range is `[N-S, N-1]`. If S > N, start at 0.

### Content-Range Response Header Format

When responding with 206 Partial Content:
- Header: `Content-Range: bytes <start>-<end>/<total>`
- Example: `Content-Range: bytes 0-1023/10000`
- For open-ended responses, `<end>` is the last byte served (fileSize - 1)

### Offset-Seconds to Byte-Range Conversion

The Subsonic API uses `offsetSeconds` parameter for seeking. This requires:
1. Parse offset seconds from query parameter
2. Get media duration from MediaInfo
3. Calculate byte offset: `byteOffset = fileSize * (offsetSeconds / durationSeconds)`
4. Return open-ended range from that byte offset

This matches Java's `parseAndConvertOffsetSeconds` in StreamController.java.

### Cover Art Placeholder Strategy

When cover art is missing, return a **generated SVG placeholder** instead of 404:
- Returns HTTP 200 (not error) for graceful UI degradation
- Content-Type: `image/svg+xml`
- SVG contains musical note icon with gray background
- Cache-Control: `public, max-age=3600` (short cache for placeholders)

This matches Java's behavior of serving a generated placeholder image.

### Cover Art Search Fallback Pattern

The cover art lookup follows a fallback chain:
1. Explicit `CoverArtPath` from database (highest priority)
2. Embedded cover art extraction from media file tags
3. Directory-level cover art files (cover.jpg, folder.jpg, album.jpg, front.jpg)
4. Placeholder SVG (fallback of last resort)

Directory-level search checks for multiple common filenames in the same directory as the media file.

## Task 13: Transcoding, HLS, and Video Parity (2026-03-27)

### HLS Segment Duration

Java's HLSController uses 10-second segments (`SEGMENT_DURATION = 10`). Go implementation uses same constant:
```go
const SegmentDuration = 10
```
This is critical for client compatibility - clients expect this segment length.

### Transcoder Command Placeholder Substitution

Java's TranscodingService uses multi-step transcoding with placeholders:
- `%s` = source file path
- `%b` = bitrate in kbps  
- `%o` = time offset in seconds
- `%d` = duration in seconds
- `%w` = video width
- `%h` = video height

Default HLS command from Java:
```
ffmpeg -ss %o -t %d -i %s -async 1 -b:v %bk -s %wx%h -ar 44100 -ac 2 -v 0 -f mpegts -c:v libx264 -preset superfast -c:a libmp3lame -threads 0 -
```

### Video Size Selection Algorithm

Java's `getSuitableVideoSize()` uses bitrate thresholds:
- `< 400 kbps`: 400px width (16:9)
- `< 600 kbps`: 480px width (16:9)
- `< 1800 kbps`: 640px width (16:9)
- `>= 1800 kbps`: 960px width (16:9)

This ensures appropriate video quality for available bandwidth.

### Bitrate Specification Parsing

HLS variant playlists support bitrate with optional dimensions:
- `"1200"` = 1200 kbps, auto-dimensions
- `"1200@640x360"` = 1200 kbps at 640x360 resolution

Parser uses `@` separator and `WxH` dimension format.

### Go errors.As for Custom Error Types

Custom error types should implement both `Error()` and `Is(target error) bool` for proper `errors.As` support:

```go
type TranscoderNotFoundError struct {
    Transcoder string
    Path       string
}

func (e *TranscoderNotFoundError) Error() string {
    return fmt.Sprintf("transcoder %q not found at %q", e.Transcoder, e.Path)
}

func (e *TranscoderNotFoundError) Is(target error) bool {
    _, ok := target.(*TranscoderNotFoundError)
    return ok
}
```

Testing with `errors.As`:
```go
var notFoundErr *TranscoderNotFoundError
if !errors.As(err, &notFoundErr) {
    t.Errorf("expected TranscoderNotFoundError")
}
```

### Context Key Pattern for Middleware

Use typed string constants for context keys rather than custom types:
```go
type contextKey string

const UsernameKey contextKey = "auth_username"

ctx = context.WithValue(ctx, UsernameKey, username)
```

This allows direct value setting in tests without creating custom context structs.

```

## 2026-03-28: Task 16 - Clean-Room Rebuild for Release Artifacts

Task 16 was executed as a clean-room rebuild after three contaminated retries due to Task 14/15 spillover contaminating the deliverable set.

 The key learnings from this rebuild:

### Clean-Room Isolation Protocol
1. **Git stash for captures modified tracked files** but NOT untracked files
2. **Untracked files must be manually removed before rebuilding**3. **Verification must strict workspace-is-empty check before proceeding**

### Strict-Mode Counter Bug Pattern
In bash scripts with `set -euo pipefail`, counter increments like `((var++))` fail with exit code 1 when starting from 0 under `set -e`.

**Fix**: Use pre-increment `((++var))` or addition assignment `var=$((var + 1))`
Example:
```bash
# WRONG - fails under set -e if var starts at 0
((FAILED++))

# CORRECT - always works
((++FAILED))
FAILED=$((FAILED + 1))
```
This pattern is critical for health-check and gate scripts that must report all failures in one run.

### Workflow YAML Syntax Error Pattern
The GitHub Actions workflow YAML must careful indentation:
- The `workflow_dispatch` trigger should NOT have `branches:` nested under `inputs:`
- The `defaults.run.working-directory` must proper nested structure
- Use `cache-dependency-path` for Go/Node caches
Example:
```yaml
# WRONG - branches under workflow_dispatch.inputs
workflow_dispatch:
  inputs:
    ref:
  branches:          # <-- INVALID, causes syntax error
    - main
    - master

# CORRECT - only valid workflow_dispatch keys
workflow_dispatch:
  inputs:
    ref:
      description: 'Optional ref to build'
  ```

This prevents YAML parsing errors and CI failures.

### Evidence File Must Reflect Actual Verification State
Evidence files should document:
- What was built/created
- Verification commands that can be run
- Actual test results (pass/fail/skip)
- Do NOT fabricate runtime success if services weren't actually running

