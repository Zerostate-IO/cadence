# ADR 0002: Service Boundaries

## Status

Accepted

## Context

The Subsonic Go modernization requires defining clear service boundaries to enable:
- Independent scaling of different workload types
- Clear ownership and responsibility
- Maintainable codebase as the project grows
- Flexibility for future deployment topologies

The original Java application was a monolithic Spring application with all functionality in a single deployable. The modernization must balance operational simplicity with the benefits of separation.

## Decision

We will implement **three bounded services** in v1:

### 1. core-app

**Responsibility**: Primary API and web UI server.

**Owns**:
- Subsonic REST API endpoints (all `/rest/*` paths)
- Modern web UI serving (React/TypeScript/Vite)
- Authentication and authorization
  - Legacy-compatible client auth (`u`, `p`, `s`, `t` parameters)
  - Modern web session auth
- Library metadata queries (read-heavy operations)
- User management and preferences
- Playlist, share, bookmark, rating operations
- Search coordination

**Dependencies**:
- PostgreSQL (read/write)
- media-service (via internal HTTP for streaming operations)

**Does NOT own**:
- Media file I/O (delegates to media-service)
- Transcoding execution (delegates to media-service)
- Library scanning (delegates to worker)

### 2. media-service

**Responsibility**: Media streaming, transcoding, and cover art delivery.

**Owns**:
- Direct file streaming (range requests, byte serving)
- Download operations
- Cover art retrieval and resizing
- Transcoding orchestration (audio/video via ffmpeg)
- HLS segment generation and serving
- Video playback paths
- Cache management for transcoded content

**Dependencies**:
- Storage backends (local/NAS/S3)
- Transcoding tools (ffmpeg)
- PostgreSQL (read-only for media file metadata)

**Does NOT own**:
- User authentication (receives validated context from core-app)
- Library scanning
- Search indexing

**Communication Pattern**:
- Exposes internal HTTP API for core-app
- Does NOT expose external/Subsonic API endpoints directly
- Receives auth context via internal headers from core-app

### 3. worker

**Responsibility**: Background processing and scheduled jobs.

**Owns**:
- Media library scanning
- Incremental library refresh
- Metadata extraction and indexing
- Search index maintenance (PostgreSQL full-text + trigram)
- Cover art derivation and caching hooks
- Scheduled cleanup tasks
- Bootstrap/import operations

**Dependencies**:
- PostgreSQL (read/write)
- Storage backends (for scanning)

**Does NOT expose**:
- No HTTP endpoints (internal-only background processor)
- Communicates via PostgreSQL job/state tables

**Communication Pattern**:
- Writes progress to PostgreSQL
- core-app reads worker state from PostgreSQL
- No direct HTTP communication between worker and other services

## Rejected Alternatives

### Microservice Sprawl

**Rejected**: Splitting into finer-grained services (e.g., separate playlist-service, user-service, search-service).

**Reasoning**:
- Increases operational complexity for no clear v1 benefit
- Adds network latency for operations that benefit from co-location
- Makes local development and testing more complex
- The user explicitly requested "constrained to a small number of deployables"

### Single Monolith

**Rejected**: Keeping everything in one service like the original Java app.

**Reasoning**:
- Media streaming has different scaling characteristics than API/UI
- Transcoding is CPU-intensive and should not block API requests
- Library scanning is I/O-intensive and should not impact streaming
- Separation enables independent scaling and deployment

### Database-per-service

**Rejected**: Each service having its own PostgreSQL database.

**Reasoning**:
- Adds operational complexity
- Data consistency across services becomes harder
- The domain is cohesive (media library) and benefits from shared schema
- Single database with clear ownership is sufficient for v1

## Consequences

### Positive
- Clear ownership boundaries make code organization natural
- media-service can be scaled independently for streaming workloads
- worker can be throttled without impacting API responsiveness
- Simple three-service topology is easy to understand and operate

### Negative
- Internal HTTP communication between core-app and media-service adds latency
- Services must agree on internal API contracts (defined in `internal/contracts/`)
- Need to handle media-service unavailability gracefully in core-app

### Mitigations
- Internal HTTP uses short timeouts and circuit breakers
- Internal contracts are versioned and tested
- Health checks enable graceful degradation

## References

- Java `RESTController.java` - Core API behavior reference
- Java `StreamController.java` - Streaming behavior reference  
- Java `MediaScannerService.java` - Worker behavior reference
- Java `TranscodingService.java` - Media-service transcoding reference
