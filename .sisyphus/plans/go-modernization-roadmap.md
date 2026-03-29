# Rebase and Rebuild Subsonic on Go

## TL;DR
> **Summary**: Rebuild Subsonic as a modern Go-based containerized platform that preserves the Subsonic API and core user functionality, replaces the JSP UI with a modern web app, and cuts over only when the new stack is complete.
> **Deliverables**:
> - Go services for core API/UI, media streaming/transcoding, and background jobs
> - PostgreSQL schema + migrations + fresh-install import/bootstrap path
> - Expanded contract/golden fixture suite for parity validation
> - New web UI with modern auth/session model layered over legacy-compatible API auth
> **Effort**: XL
> **Parallel**: YES - 5 waves
> **Critical Path**: contract definition → database/schema foundation → auth/contracts → core API parity → streaming parity → UI parity → cutover verification

## Context
### Original Request
Build a full modernization plan that preserves functionality as much as possible, drops only explicitly excluded surfaces, and results in a modern, performant, expandable system.

### Interview Summary
- Required: web UI, Subsonic API parity, future mobile support.
- Possible future capability: AirPlay2, but not a v1 driver.
- Dropped: DLNA/UPnP and Sonos.
- Deployment: containers.
- Database: PostgreSQL in a separate container.
- Storage: hybrid storage support.
- Rollout: no production coexistence required; Java is reference-only during rebuild; full cutover when Go is complete.
- Migration style: feature-area strangler during development, not live traffic splitting.
- Auth: hybrid model — preserve legacy-compatible client auth while using modern web auth/session behavior.
- Service shape: user prefers early separation, constrained to a small number of deployables.
- Frontend default: React + TypeScript + Vite.
- Search default: PostgreSQL full-text search + trigram indexing.
- Service communication default: internal HTTP/JSON between `core-app` and `media-service`; PostgreSQL-backed job/state coordination for `worker`.
- Hybrid storage default: first-class local/NAS mounts plus S3-compatible object storage support.

### Metis Review (gaps addressed)
- Constrain “split early” to a small set of deployables, not broad microservices.
- Make contract expansion and parity capture a prerequisite, not a side task.
- Treat PostgreSQL schema ownership as foundational before service implementation.
- Keep the Subsonic XML/XSD contract authoritative.
- Treat streaming/transcoding as the highest-risk parity surface.

## Work Objectives
### Core Objective
Deliver a production-ready Go-based Subsonic replacement that can be deployed as a fresh server, pointed at a media library, and fully replace the current Java application without requiring a staged production migration.

### Deliverables
- Go codebase with clear service boundaries: `core-app`, `media-service`, `worker`
- Modern web UI replacing legacy JSP pages
- Legacy-compatible Subsonic REST API and auth/error behavior for supported clients
- PostgreSQL schema, migrations, and bootstrap/import tooling
- Expanded contract/golden fixtures and parity harnesses
- Containerized local/dev/prod topology with verification commands

### Definition of Done (verifiable conditions with commands)
- `docker compose up -d` starts the full stack and health checks pass.
- `curl` against representative Subsonic endpoints returns expected XML matching contract fixtures.
- Streaming/range/HLS/transcoding scenarios pass automated checks.
- New web UI login, browse, search, playlist, and playback flows pass browser QA.
- PostgreSQL migrations apply cleanly from empty state and bootstrap/import succeeds.

### Must Have
- Preserve Subsonic API parity for in-scope features.
- Preserve media scanning, browsing, search, playlists, bookmarks, shares, cover art, download/streaming, and core admin/user flows.
- Support fresh deployment with PostgreSQL and containerized services.
- Replace JSP UI with a modern UI in the same roadmap.
- Use the existing repo as the behavioral source of truth during rebuild.

### Must NOT Have
- No DLNA/UPnP or Sonos work.
- No live production Java/Go coexistence architecture.
- No broad microservice sprawl.
- No silent wire-format changes to Subsonic XML responses for in-scope endpoints.
- No “modernization” of auth that breaks existing client token semantics.
- No reliance on manual-only validation.

## Verification Strategy
> ZERO HUMAN INTERVENTION — all verification is agent-executed.
- Test decision: tests-after for parity capture tasks; TDD for Go API/service implementation tasks.
- QA policy: every task includes agent-executed happy-path and failure-path validation.
- Evidence: `.sisyphus/evidence/task-{N}-{slug}.{ext}`
- Authoritative compatibility sources:
  - `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/RestGoldenFixtureTest.java`
  - `subsonic-main/src/test/resources/contract-fixtures/rest/`
  - `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd`

## Execution Strategy
### Parallel Execution Waves
> Target: 5-8 tasks per wave. Shared foundations are front-loaded.

Wave 1: reference baseline, scope matrix, Go workspace, container topology, PostgreSQL schema

Wave 2: bootstrap/import path, contract expansion, auth/error/version compatibility harness

Wave 3: core API parity, scanner/indexer worker, search/playlist/user/share/bookmark domains

Wave 4: media-service parity (stream/download/cover-art/transcoding/HLS/video) and new web UI shell

Wave 5: UI feature completion, storage abstraction, cutover packaging, full regression and launch verification

### Dependency Matrix (full, all tasks)
- T1 blocks T2-T16
- T2 blocks T6-T16
- T3 blocks T8-T16
- T4 blocks T5-T16
- T5 blocks T7-T16
- T6 blocks T9-T16
- T7 blocks T9-T16
- T8 blocks T9-T16
- T9 blocks T10, T14, T15, T16
- T10 blocks T14-T16
- T11 blocks T14-T16
- T12 blocks T13-T16
- T13 blocks T14-T16
- T14 and T15 block T16

### Agent Dispatch Summary
- Wave 1 → 5 tasks → deep / unspecified-high / writing
- Wave 2 → 3 tasks → deep / quick / writing
- Wave 3 → 4 tasks → unspecified-high / quick
- Wave 4 → 3 tasks → unspecified-high / visual-engineering
- Wave 5 → 1 task + final verification → deep / unspecified-high / oracle

## TODOs
> Implementation + Test = ONE task. Never separate.

- [x] 1. Freeze Java as Reference Baseline

  **What to do**: Remove or isolate superseded Kotlin/Spring strangler artifacts from active planning scope, document the Java repo as read-only behavioral oracle, and define the exact files/contracts the Go rebuild must treat as authoritative. Produce a reference-baseline note mapping API contract, auth behavior, streaming behavior, and UI behavior sources.
  **Must NOT do**: Do not extend the Java strangler work; do not add new production logic to the Java stack.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: this task sets the migration foundation and determines what is authoritative.
  - Skills: [`gitnexus-exploring`] — inspect source-of-truth surfaces precisely.
  - Omitted: [`gitnexus-refactoring`] — no code restructuring should happen here.

  **Parallelization**: Can Parallel: NO | Wave 1 | Blocks: 2-16 | Blocked By: none

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — canonical legacy REST behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/StreamController.java` — canonical streaming behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java` — canonical auth/version parameter behavior.
  - Pattern: `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/RestGoldenFixtureTest.java` — existing contract harness.
  - Pattern: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` — canonical XML schema.

  **Acceptance Criteria**:
  - [ ] A reference-baseline document exists in the new Go workspace/docs identifying authoritative Java files for API, auth, streaming, schema, and UI behavior.
  - [ ] Superseded Kotlin/Spring strangler artifacts are explicitly classified as `reference-only`, `remove-before-cutover`, or `preserve-for-fixtures`.

  **QA Scenarios**:
  ```
  Scenario: Reference inventory complete
    Tool: Bash
    Steps: Verify the baseline note lists RESTController, StreamController, RESTRequestParameterProcessingFilter, RestGoldenFixtureTest, and subsonic-rest-api.xsd.
    Expected: All five sources appear exactly once with a short responsibility note.
    Evidence: .sisyphus/evidence/task-1-reference-baseline.txt

  Scenario: Dead-strangler artifacts classified
    Tool: Bash
    Steps: Search the baseline note for CompatibilityEdge, RoutingFlag, MusicFoldersService, ShadowParityRunner.
    Expected: Each artifact has a recorded disposition.
    Evidence: .sisyphus/evidence/task-1-reference-baseline-artifacts.txt
  ```

  **Commit**: YES | Message: `chore(reference): freeze java behavior baseline` | Files: `[go-workspace docs, reference notes]`

- [x] 2. Produce Feature Scope and Parity Matrix

  **What to do**: Build a complete feature and endpoint matrix covering all legacy surfaces, classify them into `v1 core`, `v1 late-wave`, `future`, or `dropped`, and map each to API, UI, data, and streaming implications. Because the stated goal is full readiness before cutover, treat everything except explicit drops as included unless clearly marked `future` by current product direction.
  **Must NOT do**: Do not leave any endpoint or user-facing feature unclassified.

  **Recommended Agent Profile**:
  - Category: `writing` — Reason: structured scope artifact with explicit decisions.
  - Skills: [`gitnexus-exploring`] — derive the matrix from actual code and contracts.
  - Omitted: [`playwright`] — no browser automation needed yet.

  **Parallelization**: Can Parallel: NO | Wave 1 | Blocks: 6-16 | Blocked By: 1

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — endpoint inventory.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/StreamController.java` — playback/streaming endpoints.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/jsp/` — UI surface inventory.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/` — feature-domain service inventory.

  **Acceptance Criteria**:
  - [ ] Every legacy REST endpoint is classified into one of the roadmap buckets.
  - [ ] Every current UI feature area is mapped to a destination state (rebuilt, deferred, dropped).
  - [ ] Explicit drops include DLNA/UPnP and Sonos and no dropped surface is reintroduced later in the plan.

  **QA Scenarios**:
  ```
  Scenario: Endpoint matrix covers legacy surface
    Tool: Bash
    Steps: Compare counted endpoint names from RESTController/StreamController against the scope matrix inventory.
    Expected: No unmatched endpoints remain.
    Evidence: .sisyphus/evidence/task-2-parity-matrix.txt

  Scenario: Drop list enforced
    Tool: Bash
    Steps: Search the scope matrix for DLNA, UPnP, Sonos.
    Expected: Each appears only in dropped/excluded classification.
    Evidence: .sisyphus/evidence/task-2-drop-list.txt
  ```

  **Commit**: YES | Message: `docs(scope): define parity matrix for go rebuild` | Files: `[scope matrix docs]`

- [x] 3. Scaffold Go Workspace and Service Boundaries

  **What to do**: Create the Go project layout with three bounded deployables: `core-app` (API + web + auth + library domains), `media-service` (streaming/transcoding/cover-art/HLS/video), and `worker` (scanner/import/scheduled jobs). Add shared packages for contracts, config, storage abstraction, and domain types. Keep the repository cohesive and monorepo-style even if services are separate deployables.
  **Must NOT do**: Do not split into additional services; do not create a shared database-per-service model.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: foundational architecture and repo structure.
  - Skills: [`gitnexus-refactoring`] — useful for mapping boundaries cleanly from the legacy structure.
  - Omitted: [`git-master`] — no repository history work required.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 8-16 | Blocked By: 1

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaScannerService.java` — worker boundary.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/TranscodingService.java` — media-service boundary.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaFileService.java` — core domain boundary.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SecurityService.java` — core auth/user boundary.

  **Acceptance Criteria**:
  - [ ] The Go workspace compiles with empty/minimal service entrypoints for all three deployables.
  - [ ] Internal packages exist for contracts, config, domain models, storage, shared utilities, and typed internal HTTP clients.
  - [ ] A service-boundary ADR explains why only these three deployables exist in v1.

  **QA Scenarios**:
  ```
  Scenario: Workspace compiles
    Tool: Bash
    Steps: Run `go test ./...` from the new Go workspace.
    Expected: All packages compile successfully.
    Evidence: .sisyphus/evidence/task-3-go-workspace.txt

  Scenario: Boundary ADR present
    Tool: Bash
    Steps: Verify the ADR mentions core-app, media-service, worker, and excludes broader microservice split.
    Expected: All three services and the anti-sprawl guardrail are documented.
    Evidence: .sisyphus/evidence/task-3-service-boundaries.txt
  ```

  **Commit**: YES | Message: `feat(infra): scaffold go workspace and service boundaries` | Files: `[go.mod, cmd/, internal/, docs/]`

- [x] 4. Create Container and Runtime Topology

  **What to do**: Build the containerized development and production topology with Docker Compose (or equivalent) for `core-app`, `media-service`, `worker`, and `postgres`. Add health checks, service discovery, config injection, media-library mounts, and hybrid storage configuration seams. Treat bind-mounted/NAS libraries as first-class and include S3-compatible object storage provider support in the runtime configuration model.
  **Must NOT do**: Do not require Kubernetes; do not depend on manual host setup beyond mounted media paths and env/config.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: deployment topology defines local dev and runtime shape.
  - Skills: []
  - Omitted: [`playwright`] — no browser work yet.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 9-16 | Blocked By: 1

  **References**:
  - Pattern: `.github/workflows/compatibility-gate.yml` — CI expectations to preserve.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml` — current endpoint families needing runtime routing.
  - Pattern: `subsonic-main/src/main/resources/log4j.properties` — current config style to replace with typed config.

  **Acceptance Criteria**:
  - [ ] One command starts the full local stack.
  - [ ] Health endpoints confirm readiness for all services.
  - [ ] Media paths are configurable as mounted storage and storage-provider config stubs exist for future object-backed support.

  **QA Scenarios**:
  ```
  Scenario: Local stack boots
    Tool: Bash
    Steps: Run `docker compose up -d` and then query each service health endpoint.
    Expected: core-app, media-service, worker, and postgres report healthy.
    Evidence: .sisyphus/evidence/task-4-compose-health.txt

  Scenario: Misconfigured media mount fails clearly
    Tool: Bash
    Steps: Start the stack with an invalid media mount path.
    Expected: scanner/worker logs a clear storage-path validation error and exits non-zero.
    Evidence: .sisyphus/evidence/task-4-storage-error.txt
  ```

  **Commit**: YES | Message: `feat(infra): add container runtime topology` | Files: `[Dockerfiles, compose files, config templates]`

- [x] 5. Design PostgreSQL Schema and Migration Framework

  **What to do**: Design the new PostgreSQL schema for users, media items, artists, albums, tracks, playlists, shares, bookmarks, scan jobs, transcode jobs, sessions, and provider-backed storage metadata. Establish a migration framework from day one and define indexing strategy, search strategy (`tsvector` + trigram), and ID policy. Preserve legacy client-facing identifiers through translation layers where needed rather than leaking schema internals to clients.
  **Must NOT do**: Do not defer schema design until after handler implementation; do not rely on ad hoc SQL without migrations.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: schema and migration policy are structural architecture decisions.
  - Skills: []
  - Omitted: [`gitnexus-refactoring`] — this is greenfield database design.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 6-16 | Blocked By: 1

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/` — legacy relational model and query responsibilities.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SearchService.java` — search requirements to preserve.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — identifier expectations across API surfaces.

  **Acceptance Criteria**:
  - [ ] Initial schema ADR exists and names every major aggregate and owning service.
  - [ ] Migration tooling is installed and an initial migration creates the full baseline schema from empty state.
  - [ ] ID translation policy is documented for legacy API identifiers versus internal PostgreSQL keys.

  **QA Scenarios**:
  ```
  Scenario: Fresh schema migration succeeds
    Tool: Bash
    Steps: Create an empty PostgreSQL database and run the migration tool from zero.
    Expected: All baseline migrations apply without manual intervention.
    Evidence: .sisyphus/evidence/task-5-schema-migrate.txt

  Scenario: Invalid migration order fails safely
    Tool: Bash
    Steps: Attempt to run a later migration against an empty schema.
    Expected: Migration tool aborts with a clear dependency/order error.
    Evidence: .sisyphus/evidence/task-5-schema-error.txt
  ```

  **Commit**: YES | Message: `feat(db): add postgres baseline schema and migration framework` | Files: `[migrations, db docs, schema ADR]`

- [x] 6. Build Fresh-Server Bootstrap and Import Tooling

  **What to do**: Implement the tooling that initializes a new server against an existing media library and populates PostgreSQL with required bootstrap data. Because existing installs are not being migrated in-place, focus on import/bootstrap from library + optional export/reference data rather than dual-write or staged cutover machinery. Include import paths for users/settings/library metadata that are still worth carrying forward from the Java reference where feasible.
  **Must NOT do**: Do not design dual-write or live-sync migration flows.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: operationally critical but self-contained tooling.
  - Skills: []
  - Omitted: [`playwright`] — non-UI task.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: 16 | Blocked By: 2, 5

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaScannerService.java` — scan/bootstrap behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/` — reference data that may need import mapping.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SettingsService.java` — settings/bootstrap domain.

  **Acceptance Criteria**:
  - [ ] A new PostgreSQL instance can be initialized and pointed at a media library with one documented command.
  - [ ] The bootstrap/import path is idempotent or safely restartable after interruption.
  - [ ] Imported/bootstrap data includes enough state to let the new server run without manual DB edits.

  **QA Scenarios**:
  ```
  Scenario: Fresh bootstrap succeeds
    Tool: Bash
    Steps: Run the bootstrap/import tool against an empty PostgreSQL database and a mounted test media library.
    Expected: Database is populated and the scanner reports completion.
    Evidence: .sisyphus/evidence/task-6-bootstrap.txt

  Scenario: Interrupted bootstrap resumes safely
    Tool: Bash
    Steps: Interrupt the bootstrap midway, then rerun it.
    Expected: Tool resumes or restarts safely without duplicate key or partial-state corruption.
    Evidence: .sisyphus/evidence/task-6-bootstrap-resume.txt
  ```

  **Commit**: YES | Message: `feat(import): add fresh-server bootstrap and import tooling` | Files: `[cmd/import, worker/bootstrap code, docs]`

- [x] 7. Expand Golden Fixtures and Parity Harnesses

  **What to do**: Expand the contract/golden fixture suite to cover every `v1 core` and `v1 late-wave` endpoint/behavior identified in the scope matrix, including auth failures, version checks, error codes, shares, playlists, bookmarks, search, cover art, stream/download, and representative video/HLS cases. Add fixture capture tools and XML/XSD validation harnesses in the Go workspace.
  **Must NOT do**: Do not begin broad API implementation before in-scope contracts are captured.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: behavior capture is the compatibility gate for the whole program.
  - Skills: []
  - Omitted: [`visual-engineering`] — no frontend work here.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: 8-16 | Blocked By: 2, 5

  **References**:
  - Pattern: `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/RestGoldenFixtureTest.java` — existing fixture pattern.
  - Pattern: `subsonic-main/src/test/resources/contract-fixtures/rest/` — current fixture layout.
  - Pattern: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` — XML validation target.

  **Acceptance Criteria**:
  - [ ] All in-scope endpoints have fixture coverage and validation tests.
  - [ ] Fixture capture tooling can regenerate or refresh fixtures from the Java reference environment.
  - [ ] XML responses are validated against the existing XSD where applicable.

  **QA Scenarios**:
  ```
  Scenario: Fixture suite complete
    Tool: Bash
    Steps: Run the contract-fixture inventory command against the scope matrix.
    Expected: 100% of in-scope endpoints/features report fixture coverage.
    Evidence: .sisyphus/evidence/task-7-fixture-coverage.txt

  Scenario: XSD validation catches drift
    Tool: Bash
    Steps: Intentionally validate a malformed fixture against the XSD harness.
    Expected: Validation fails with a schema error.
    Evidence: .sisyphus/evidence/task-7-xsd-error.txt
  ```

  **Commit**: YES | Message: `test(contract): expand golden fixtures for go parity` | Files: `[fixtures, capture scripts, validation harness]`

- [x] 8. Implement Auth, Version, Error, and ID Compatibility Core

  **What to do**: Implement the compatibility layer in `core-app` that preserves Subsonic request parameter handling (`u`, `p`, `s`, `t`, `v`, `c`), version negotiation, error precedence, legacy-compatible token auth, and legacy client-visible ID formats. Layer modern web sessions/auth on top for the new UI without changing client-facing Subsonic auth semantics for supported API consumers.
  **Must NOT do**: Do not replace legacy-compatible client auth with JWT-only flows; do not alter error codes or ordering.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: high-risk compatibility surface touching all API work.
  - Skills: []
  - Omitted: [`visual-engineering`] — backend/auth task.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: 9-16 | Blocked By: 3, 5, 7

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java` — auth/version/error ordering.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — response error codes and ID use.
  - Test: `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/` — contract tests to match.

  **Acceptance Criteria**:
  - [ ] Supported client auth flows succeed with legacy-compatible request parameters.
  - [ ] Failure ordering and XML error responses match fixture expectations.
  - [ ] New web UI auth/session flow is isolated from API compatibility behavior.

  **QA Scenarios**:
  ```
  Scenario: Legacy token auth succeeds
    Tool: Bash
    Steps: Run a fixture-backed curl request using `u`, `s`, and `t` against a protected endpoint.
    Expected: XML response matches the expected fixture and returns success.
    Evidence: .sisyphus/evidence/task-8-auth-ok.txt

  Scenario: Missing/invalid auth fails correctly
    Tool: Bash
    Steps: Call the same endpoint with missing or invalid auth/version parameters.
    Expected: XML error code and precedence match the legacy fixture exactly.
    Evidence: .sisyphus/evidence/task-8-auth-error.txt
  ```

  **Commit**: YES | Message: `feat(auth): implement legacy-compatible auth and error core` | Files: `[core-app auth/middleware/compat packages]`

- [x] 9. Implement Core Browse/System/Search API Domains

  **What to do**: Implement the in-scope `core-app` API domains for system info, library browsing, indexes, artists/albums/tracks navigation, metadata lookup, and search endpoints against PostgreSQL and fixture-backed contracts. Use the feature matrix to define exact endpoint coverage and enforce parity through TDD against fixtures.
  **Must NOT do**: Do not ship endpoints without contract coverage; do not improvise new response shapes.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: large central API slice with multiple data domains.
  - Skills: []
  - Omitted: [`playwright`] — no browser work yet.

  **Parallelization**: Can Parallel: YES | Wave 3 | Blocks: 10, 14-16 | Blocked By: 5, 7, 8

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — browse/system/search behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaFileService.java` — lookup and metadata logic.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SearchService.java` — search requirements.
  - Test: `subsonic-main/src/test/resources/contract-fixtures/rest/` — fixture outputs.

  **Acceptance Criteria**:
  - [ ] All browse/system/search endpoints in the scope matrix pass fixture-backed contract tests.
  - [ ] Search behavior is backed by the chosen PostgreSQL search strategy and documented.
  - [ ] ID translation works for all browse/system/search responses and requests.

  **QA Scenarios**:
  ```
  Scenario: Browse and search endpoints match fixtures
    Tool: Bash
    Steps: Run the API contract suite for system, indexes, music directory, genres, and search endpoints.
    Expected: All tests pass and XML matches expected fixtures.
    Evidence: .sisyphus/evidence/task-9-browse-search.txt

  Scenario: Unknown IDs fail correctly
    Tool: Bash
    Steps: Query browse/search endpoints with invalid legacy-style IDs.
    Expected: Error responses match the expected legacy-compatible contract.
    Evidence: .sisyphus/evidence/task-9-invalid-id.txt
  ```

  **Commit**: YES | Message: `feat(api): add core browse and search domains` | Files: `[core-app handlers/services/repos/tests]`

- [x] 10. Implement User, Playlist, Share, Bookmark, Rating, and Admin API Domains

  **What to do**: Implement the in-scope non-streaming user-interaction domains: user management, playlists, shares, bookmarks/play queue, ratings/starred behavior, and the admin/API surfaces required for a usable modernized system. Enforce fixture-backed parity and align permission checks with legacy behavior where client-visible.
  **Must NOT do**: Do not defer permission and ownership checks; do not invent new API semantics for playlist/share/bookmark flows.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: multiple related product domains with auth/ownership rules.
  - Skills: []
  - Omitted: [`visual-engineering`] — API/domain task.

  **Parallelization**: Can Parallel: YES | Wave 3 | Blocks: 15-16 | Blocked By: 5, 7, 8, 9

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — domain behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SecurityService.java` — permission and user behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/` — relational ownership patterns.

  **Acceptance Criteria**:
  - [ ] In-scope user/playlist/share/bookmark/rating/admin endpoints pass contract tests.
  - [ ] Ownership and auth constraints are enforced consistently.
  - [ ] Admin-required routes reject under-privileged callers with expected responses.

  **QA Scenarios**:
  ```
  Scenario: User-domain contract suite passes
    Tool: Bash
    Steps: Run fixture-backed tests for playlists, shares, bookmarks, ratings, and user/admin endpoints.
    Expected: All in-scope tests pass.
    Evidence: .sisyphus/evidence/task-10-user-domains.txt

  Scenario: Unauthorized access blocked
    Tool: Bash
    Steps: Call admin or other-user-owned resource endpoints with a non-admin or wrong user.
    Expected: Access is denied with the expected contract response.
    Evidence: .sisyphus/evidence/task-10-authz-error.txt
  ```

  **Commit**: YES | Message: `feat(api): add user playlist share and admin domains` | Files: `[core-app handlers/services/repos/tests]`

- [x] 11. Implement Worker for Scanning, Indexing, and Scheduled Jobs

  **What to do**: Build the `worker` service to own library scans, metadata extraction, incremental refresh, cover-art derivation hooks, search indexing maintenance, scheduled tasks, and any bootstrap/import continuation work. Define clear ownership between `worker` and `core-app` so live request handlers never perform heavy scan jobs inline.
  **Must NOT do**: Do not let `core-app` become responsible for long-running scans or scheduled work.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: background-processing boundaries and data consistency matter.
  - Skills: []
  - Omitted: [`playwright`] — non-UI domain.

  **Parallelization**: Can Parallel: YES | Wave 3 | Blocks: 14-16 | Blocked By: 3, 5

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaScannerService.java` — scan behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaFileService.java` — metadata relationships.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SearchService.java` — indexing/search refresh expectations.

  **Acceptance Criteria**:
  - [ ] Worker can perform a full library scan and incremental rescan.
  - [ ] Scan progress/state is visible to the rest of the system.
  - [ ] Scheduled/background jobs run outside request paths.

  **QA Scenarios**:
  ```
  Scenario: Full and incremental scans work
    Tool: Bash
    Steps: Run a full scan on a seeded library, then modify one file and trigger an incremental scan.
    Expected: Initial ingest succeeds and only changed content is refreshed on incremental scan.
    Evidence: .sisyphus/evidence/task-11-scan.txt

  Scenario: Broken media file handled safely
    Tool: Bash
    Steps: Include a corrupt/unreadable file in the library and run a scan.
    Expected: Worker logs the failure, skips the bad file, and completes without crashing.
    Evidence: .sisyphus/evidence/task-11-scan-error.txt
  ```

  **Commit**: YES | Message: `feat(worker): implement scanning and scheduled jobs` | Files: `[worker code, job tables, scan tests]`

- [x] 12. Implement Media-Service for Streaming, Download, Cover Art, and Range Requests

  **What to do**: Build `media-service` to handle direct streaming, downloads, cover-art delivery, range requests, and playback-oriented media response behavior. Keep request semantics, headers, and byte-range handling compatible with expected clients. Route all heavy file-serving logic through this service and integrate with `core-app` auth/context.
  **Must NOT do**: Do not push streaming/file-serving logic back into `core-app`; do not treat cover-art as an afterthought.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: performance-critical service with subtle HTTP behavior.
  - Skills: []
  - Omitted: [`visual-engineering`] — backend media path.

  **Parallelization**: Can Parallel: YES | Wave 4 | Blocks: 13-16 | Blocked By: 3, 5, 7, 8

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/StreamController.java` — canonical streaming behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/TranscodingService.java` — media pipeline integration points.
  - Test: `subsonic-main/src/test/resources/contract-fixtures/rest/` — cover-art/system fixture patterns.

  **Acceptance Criteria**:
  - [ ] Direct stream/download endpoints return correct status codes, headers, and byte ranges.
  - [ ] Cover-art responses work for all in-scope ID/entity types.
  - [ ] Media-service can be reached from `core-app` through the defined service contract without leaking internal DB details.

  **QA Scenarios**:
  ```
  Scenario: Range request succeeds
    Tool: Bash
    Steps: Request a known media file with `Range: bytes=0-1023`.
    Expected: HTTP 206 with valid `Content-Range` and 1024 bytes returned.
    Evidence: .sisyphus/evidence/task-12-range.txt

  Scenario: Missing media/cover art fails correctly
    Tool: Bash
    Steps: Request a nonexistent media item and nonexistent cover-art ID.
    Expected: Service returns the expected legacy-compatible failure behavior without crashing.
    Evidence: .sisyphus/evidence/task-12-media-error.txt
  ```

  **Commit**: YES | Message: `feat(stream): add media service for streaming and cover art` | Files: `[media-service handlers, file IO, tests]`

- [x] 13. Implement Transcoding, HLS, and Video Parity

  **What to do**: Extend `media-service` to support transcoding orchestration, HLS generation/serving, and video playback paths required by the parity matrix. Externalize ffmpeg/tooling config, enforce job isolation, and validate output semantics closely enough for supported clients and the new UI.
  **Must NOT do**: Do not assume audio-only unless the scope matrix explicitly marks video as future; do not hide transcoder failures behind generic 500s.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: highest-risk media fidelity surface with subprocess orchestration.
  - Skills: []
  - Omitted: [`gitnexus-refactoring`] — greenfield media implementation.

  **Parallelization**: Can Parallel: YES | Wave 4 | Blocks: 15-16 | Blocked By: 11, 12

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/TranscodingService.java` — transcoding responsibilities.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/StreamController.java` — HLS/video/stream orchestration expectations.

  **Acceptance Criteria**:
  - [ ] Supported transcoding flows complete successfully through configured media tools.
  - [ ] HLS endpoints produce usable playlists/segments for supported clients.
  - [ ] Video playback paths defined in scope pass contract or behavioral tests.

  **QA Scenarios**:
  ```
  Scenario: Audio/video transcoding works
    Tool: Bash
    Steps: Request a known transcoded media variant through the media-service.
    Expected: Output is produced with expected content type and playable result.
    Evidence: .sisyphus/evidence/task-13-transcode.txt

  Scenario: Missing ffmpeg or bad transcode profile fails clearly
    Tool: Bash
    Steps: Start media-service with invalid transcoder configuration and request a transcode.
    Expected: Request fails with a clear operational error and no hung worker/process.
    Evidence: .sisyphus/evidence/task-13-transcode-error.txt
  ```

  **Commit**: YES | Message: `feat(stream): add transcoding hls and video parity` | Files: `[media-service transcoding/HLS/video code, tests]`

- [ ] 14. Build New Web UI Shell and Modern Session Experience

  **What to do**: Build the new modern web UI in React + TypeScript + Vite, including routing, layout, login/session handling, playback shell, and API integration against the new Go backend. Make the UI consume the same stable contracts the API roadmap is validating. Keep the UI build and deployment integrated into the containerized topology.
  **Must NOT do**: Do not couple UI behavior to unstable/private backend internals; do not recreate JSP server-rendering patterns.

  **Recommended Agent Profile**:
  - Category: `visual-engineering` — Reason: frontend architecture and UX-heavy foundation.
  - Skills: [`frontend-ui-ux`] — establish a modern, maintainable UI baseline.
  - Omitted: [`playwright`] — verification comes in QA scenarios, not implementation guidance.

  **Parallelization**: Can Parallel: YES | Wave 4 | Blocks: 15-16 | Blocked By: 3, 4, 8, 9

  **References**:
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/jsp/` — legacy feature surfaces the new UI must replace.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml` — major route families to preserve.

  **Acceptance Criteria**:
  - [ ] Login/session flow works end-to-end with the hybrid auth design.
  - [ ] App shell supports authenticated navigation, global search entry, player shell, and admin access routing.
  - [ ] Frontend build is integrated into the container/dev workflow.

  **QA Scenarios**:
  ```
  Scenario: Web UI login and shell load
    Tool: Playwright
    Steps: Open the web app, sign in with a seeded user, and navigate to the main shell.
    Expected: Login succeeds, shell renders, and authenticated API calls succeed.
    Evidence: .sisyphus/evidence/task-14-ui-shell.png

  Scenario: Expired/invalid session handled gracefully
    Tool: Playwright
    Steps: Invalidate the session token/cookie and navigate to a protected route.
    Expected: User is redirected to login or shown a clear re-auth prompt without a blank/error screen.
    Evidence: .sisyphus/evidence/task-14-ui-auth-error.png
  ```

  **Commit**: YES | Message: `feat(ui): add modern web app shell and auth flow` | Files: `[frontend app, auth/session integration, build config]`

- [ ] 15. Complete UI and Late-Wave Feature Parity

  **What to do**: Implement the remaining user-facing pages and any `v1 late-wave` features from the parity matrix, including library views, album/artist pages, queue/playlist flows, shares, bookmarks, admin/settings, and any retained auxiliary domains (for example podcasts or lyrics) that were not explicitly dropped. Ensure the UI exercises the new API rather than embedding business rules client-side.
  **Must NOT do**: Do not let auxiliary/late-wave features bypass the parity matrix; do not silently drop retained features.

  **Recommended Agent Profile**:
  - Category: `visual-engineering` — Reason: broad UI parity plus coordinated backend wiring.
  - Skills: [`frontend-ui-ux`] — maintain product cohesion while reaching parity.
  - Omitted: [`gitnexus-impact-analysis`] — roadmap already defines scope boundaries.

  **Parallelization**: Can Parallel: YES | Wave 5 | Blocks: 16 | Blocked By: 9, 10, 13, 14

  **References**:
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/jsp/` — existing pages and flows to replace.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/` — retained auxiliary features from the parity matrix.
  - Test: `subsonic-main/src/test/resources/contract-fixtures/rest/` — backend behavior the UI depends on.

  **Acceptance Criteria**:
  - [ ] All `v1 core` UI journeys and all retained `v1 late-wave` UI journeys are implemented.
  - [ ] No page relies on direct DB access or unpublished service internals.
  - [ ] Auxiliary retained features in the parity matrix are either implemented or explicitly deferred to a future milestone with no contradiction.

  **QA Scenarios**:
  ```
  Scenario: Core user journeys pass
    Tool: Playwright
    Steps: Log in, browse library, open an album, play a track, search, edit a playlist, and access settings/admin as appropriate.
    Expected: All flows complete successfully without console or network errors.
    Evidence: .sisyphus/evidence/task-15-ui-flows.png

  Scenario: Retained late-wave feature behaves correctly
    Tool: Playwright
    Steps: Exercise one retained auxiliary feature from the parity matrix (for example podcast browse, lyrics, or share view).
    Expected: The feature works end-to-end or is absent only if the parity matrix marks it future/dropped.
    Evidence: .sisyphus/evidence/task-15-late-wave-feature.png
  ```

  **Commit**: YES | Message: `feat(ui): complete parity journeys and late-wave features` | Files: `[frontend pages/components, api integration, tests]`

- [x] 16. Package Cutover Release and Full Regression Gate

  **What to do**: Produce the final release candidate for full cutover: finalized containers, seed/bootstrap docs, config examples, operational runbooks, parity reports, and a complete automated regression gate spanning API, UI, import/bootstrap, scanner, search, and streaming. This task prepares the new system to become the new server pointed at the library, with no expectation of live coexistence.
  **Must NOT do**: Do not declare readiness without passing the full regression suite; do not leave launch steps implicit.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: final integration, packaging, and release-readiness gate.
  - Skills: []
  - Omitted: [`gitnexus-refactoring`] — this is release integration and verification.

  **Parallelization**: Can Parallel: NO | Wave 5 | Blocks: F1-F4 | Blocked By: 6, 9, 10, 11, 12, 13, 14, 15

  **References**:
  - Pattern: `.github/workflows/compatibility-gate.yml` — preserve CI gating discipline.
  - Pattern: `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/RestGoldenFixtureTest.java` — regression baseline style.
  - Pattern: `subsonic-main/src/test/resources/contract-fixtures/rest/` — fixture-backed parity expectations.

  **Acceptance Criteria**:
  - [ ] Release candidate containers build and run from clean checkout.
  - [ ] Full regression suite passes across API, UI, bootstrap/import, scanner, and media-service behavior.
  - [ ] Runbooks describe fresh-server setup, library mounting, bootstrap/import, verification, and rollback to the legacy server if cutover is rejected before launch.

  **QA Scenarios**:
  ```
  Scenario: Release candidate passes end-to-end regression
    Tool: Bash
    Steps: From clean checkout run the documented build/test/release-candidate command sequence.
    Expected: All services build, tests pass, containers start, and regression suite reports success.
    Evidence: .sisyphus/evidence/task-16-release-regression.txt

  Scenario: Misconfigured production env is caught before launch
    Tool: Bash
    Steps: Omit a required env var or PostgreSQL credential and run the documented startup flow.
    Expected: Startup validation fails clearly before partial launch.
    Evidence: .sisyphus/evidence/task-16-release-error.txt
  ```

  **Commit**: YES | Message: `chore(release): package full-cutover candidate and regression gate` | Files: `[compose/release config, runbooks, CI/regression jobs]`

## Final Verification Wave (MANDATORY — after ALL implementation tasks)
> 4 review agents run in PARALLEL. ALL must APPROVE. Present consolidated results to user and get explicit "okay" before completing.
> **Do NOT auto-proceed after verification. Wait for user's explicit approval before marking work complete.**
> **Never mark F1-F4 as checked before getting user's okay.** Rejection or user feedback -> fix -> re-run -> present again -> wait for okay.
- [x] F1. Plan Compliance Audit — oracle
- [x] F2. Code Quality Review — unspecified-high
- [x] F3. Real Manual QA — unspecified-high (+ playwright if UI)
- [x] F4. Scope Fidelity Check — deep

## Commit Strategy
- Use vertical-slice commits: `feat(schema):`, `feat(auth):`, `feat(api):`, `feat(worker):`, `feat(stream):`, `feat(ui):`, `feat(import):`, `test(contract):`, `chore(infra):`.
- Never combine schema changes and unrelated logic in one commit.
- Every in-scope endpoint commit must include its verification coverage.

## Success Criteria
- Fresh deployment works end-to-end with PostgreSQL and containerized services.
- In-scope API endpoints match expected contract behavior.
- New UI covers the agreed user journeys and passes automated browser QA.
- Streaming/transcoding behavior is validated, not assumed.
- Java can be retired after final verification without leaving required functionality behind.
