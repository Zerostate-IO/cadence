# Subsonic Rebase/Rebuild Architecture Plan (Compatibility-First)

## TL;DR
> **Summary**: Rebuild Subsonic on Kotlin + Spring Boot 3 (Java 21) using a compatibility-first strangler architecture, running side-by-side with a containerized legacy parity oracle until all contracts and quality targets pass.
> **Deliverables**:
> - Decision-locked target architecture for backend, storage, search, auth, and audio pipeline
> - Docker Compose runtime topology with host-mounted library rules and rollback controls
> - Route-by-route compatibility migration blueprint across REST, Sonos SOAP, WAP, and JSP web UI
> - Verification framework for contract parity, load (30 users), scale (500k+ tracks), and audio quality
> - Execution-ready implementation backlog with dependencies and acceptance criteria
> **Effort**: XL
> **Parallel**: YES - 3 waves
> **Critical Path**: Task 1 -> Task 2 -> Task 8 -> Task 12 -> Task 15

## Context
### Original Request
- Rebase/rebuild instead of proving old stack still builds; choose modern backend/tech/frameworks.
- Must run in Docker Compose with host-mounted music library folders.
- Preserve as much existing functionality and UI behavior/layout as possible.
- Target 500k+ library scale for roughly 30 users.
- Prioritize highest possible audio quality for web and mobile clients.

### Interview Summary
- Legacy build verification is deprioritized unless needed for migration confidence.
- User selected side-by-side containerized legacy runtime as parity oracle.
- User selected Kotlin + Spring Boot 3 (Java 21 target runtime).
- User selected JSP-first UI preservation strategy.
- User selected tests-after delivery model.

### Metis Review (gaps addressed)
- Added explicit operational guardrails for transcoding, scan isolation, rollback timing, and Unicode path handling.
- Added acceptance criteria for Docker runtime verification, load tests, and audio/transcode validation.
- Added edge-case coverage for partial scan failures, disk pressure, and degraded-mode streaming.
- Scoped migration to compatibility-preserving modernization; no early feature redesign.

## Work Objectives
### Core Objective
- Deliver a decision-complete modernization architecture and migration program that preserves existing contracts/UI while moving to a scalable, compose-native Kotlin/Spring stack.

### Deliverables
- Target architecture specification (app, scanner, transcoder, db, cache, proxy).
- Compatibility boundary and adapter contract for REST/SOAP/WAP/UI.
- Data and index strategy for 500k+ libraries.
- Audio quality policy and transcoding decision matrix.
- Route-level rollout/rollback playbook and milestone gates.

### Definition of Done (verifiable conditions with commands)
- `docker compose -f docker-compose.yml config` validates with no errors.
- Contract command set defined and executable in CI (`*Contract*`, golden fixtures, parity checks).
- Load gate defined for 30 concurrent users with explicit p95 and failure thresholds.
- Audio gate defined for direct-play preference and transcode validation artifacts.
- Rollback steps defined with measurable completion target (<60s routing rollback).

### Must Have
- Strict backward compatibility for existing API/remote clients in this track.
- Host-mounted library directories as read-only to app/scanner/transcoder.
- Side-by-side legacy parity oracle until migration gates pass.
- JSP UI behavior/layout parity prioritized before UI replatform decisions.

### Must NOT Have (guardrails, AI slop patterns, scope boundaries)
- No big-bang rewrite or immediate decommission of legacy runtime.
- No removal/renaming of externally visible routes during migration.
- No silent API behavior drift masked as modernization.
- No default lossy transcoding when direct play is possible.
- No production cutover without parity and rollback evidence.

## Verification Strategy
> ZERO HUMAN INTERVENTION — all verification is agent-executed.
- Test decision: tests-after using existing contract harness patterns plus new migration verification suites.
- QA policy: every task includes happy-path and failure/edge scenarios.
- Evidence: `.sisyphus/evidence/task-{N}-{slug}.{ext}`

## Execution Strategy
### Parallel Execution Waves
> Target: 5-8 tasks per wave.

Wave 1: target architecture and non-negotiable guardrails (Tasks 1-6)
Wave 2: compatibility adapter and migration internals (Tasks 7-11)
Wave 3: rollout, verification, and execution packaging (Tasks 12-15)

### Dependency Matrix (full, all tasks)
- 1: blocks 2, 7, 8, 12
- 2: blocks 8, 12
- 3: blocks 8, 13
- 4: blocks 10, 11
- 5: blocks 11, 13
- 6: blocks 13, 14
- 7: blocks 8, 9, 10, 11
- 8: blocks 12, 15
- 9: blocks 12
- 10: blocks 12, 15
- 11: blocks 12, 13
- 12: blocks 15
- 13: blocks 15
- 14: blocks 15
- 15: terminal

### Agent Dispatch Summary (wave -> task count -> categories)
- Wave 1 -> 6 tasks -> deep, unspecified-high, writing
- Wave 2 -> 5 tasks -> deep, unspecified-high, quick
- Wave 3 -> 4 tasks -> deep, unspecified-high, writing

## TODOs
> Implementation + Test = ONE task. Never separate.
> EVERY task includes Agent Profile + Parallelization + QA Scenarios.

- [ ] 1. Lock Target Runtime And Compose Topology

  **What to do**: Finalize target runtime to Kotlin + Spring Boot 3 on Java 21 and produce canonical `docker-compose.yml` topology (`proxy`, `app`, `scanner`, `transcoder`, `postgres`, `redis`, optional `legacy`). Define mount semantics: `/library` read-only, `/cache` writable, `/config` writable, explicit UID/GID strategy.
  **Must NOT do**: Do not introduce Kubernetes or multi-host orchestration in this track.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: architecture decisions become baseline for all downstream work.
  - Skills: `[]` — no special skill required.
  - Omitted: `playwright` — no browser automation needed.

  **Parallelization**: Can Parallel: NO | Wave 1 | Blocks: 2, 7, 8, 12 | Blocked By: none

  **References**:
  - Pattern: `subsonic-booter/src/main/script/subsonic.sh` — legacy runtime/env assumptions to map into compose.
  - Pattern: `subsonic-installer-rpm/src/subsonic.spec` — filesystem/runtime paths currently expected.
  - Pattern: `.sisyphus/evidence/task-2-architecture-map.md` — module and request-flow mapping.
  - External: `https://docs.spring.io/spring-boot/docs/3.3.0/reference/html/` — runtime/deployment conventions.

  **Acceptance Criteria**:
  - [ ] Compose topology and volume rules documented in plan artifacts.
  - [ ] Every service has explicit CPU/memory limits and dependency ordering.
  - [ ] Read-only library guarantee defined and testable.

  **QA Scenarios**:
  ```text
  Scenario: Compose syntax and mounts validate
    Tool: Bash
    Steps: Run `docker compose -f docker-compose.yml config` and `docker compose config --services`.
    Expected: Exit code 0; includes proxy/app/scanner/transcoder/postgres/redis.
    Evidence: .sisyphus/evidence/task-1-compose-topology.txt

  Scenario: Write attempts to /library are blocked
    Tool: Bash
    Steps: Run `docker compose run --rm app sh -lc 'touch /library/.write-test'`.
    Expected: Command fails with read-only filesystem error.
    Evidence: .sisyphus/evidence/task-1-compose-topology-error.txt
  ```

  **Commit**: YES | Message: `feat(architecture): define compose runtime topology and mount policy` | Files: `docker-compose.yml`, `docs/architecture/*`

- [ ] 2. Build Legacy Docker Parity Oracle

  **What to do**: Containerize legacy Subsonic runtime with pinned Java/ffmpeg dependencies as a temporary parity oracle. Expose legacy through proxy namespace and route only for parity checks.
  **Must NOT do**: Do not route production traffic permanently to this container after parity is complete.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: legacy runtime packaging and dependency pinning are operationally sensitive.
  - Skills: `[]` — no special skill required.
  - Omitted: `frontend-ui-ux` — not UI work.

  **Parallelization**: Can Parallel: NO | Wave 1 | Blocks: 8, 12 | Blocked By: 1

  **References**:
  - Pattern: `subsonic-main/pom.xml` — legacy dependency/runtime assumptions.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml` — exposed route surfaces.
  - Pattern: `.sisyphus/evidence/task-1-baseline-snapshot.md` — known baseline behavior.

  **Acceptance Criteria**:
  - [ ] Legacy container boots and responds on `/rest/ping.view`.
  - [ ] Legacy image pins transcoder/runtime versions explicitly.
  - [ ] Oracle mode can be disabled with one config flag.

  **QA Scenarios**:
  ```text
  Scenario: Legacy parity endpoint is reachable
    Tool: Bash
    Steps: Run `curl -s 'http://localhost:4040/rest/ping.view?u=admin&p=admin&v=1.13.0&c=oracle'`.
    Expected: XML includes `status="ok"`.
    Evidence: .sisyphus/evidence/task-2-legacy-oracle.txt

  Scenario: Legacy container start fails when required env missing
    Tool: Bash
    Steps: Start legacy service without required config env.
    Expected: Container exits non-zero with clear startup error.
    Evidence: .sisyphus/evidence/task-2-legacy-oracle-error.txt
  ```

  **Commit**: YES | Message: `feat(parity): add legacy docker oracle runtime` | Files: `docker/*`, `docker-compose.yml`

- [ ] 3. Freeze Compatibility Surface Matrix

  **What to do**: Produce definitive compatibility matrix for REST/SOAP/WAP/JSP/stream surfaces and define exact parity assertions (params, auth modes, error codes, response envelope ordering where relevant).
  **Must NOT do**: Do not introduce endpoint redesign or new semantics.

  **Recommended Agent Profile**:
  - Category: `writing` — Reason: contract definition and traceability documentation.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — needs careful completeness review.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 8, 13 | Blocked By: none

  **References**:
  - Pattern: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` — REST schema contract.
  - Pattern: `subsonic-sonos-api/src/main/resources/sonos-1.1.wsdl` — SOAP operations contract.
  - Pattern: `.sisyphus/evidence/task-3-contract-inventory.md` — full inventory source.
  - Pattern: `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/VersionContractTest.java` — version and error behavior.

  **Acceptance Criteria**:
  - [ ] Matrix includes all externally visible surfaces and auth invariants.
  - [ ] Every row has source path reference and verification command.
  - [ ] Explicit non-goals list prevents scope creep.

  **QA Scenarios**:
  ```text
  Scenario: Contract matrix references are valid
    Tool: Bash
    Steps: For every path in matrix, run existence checks in CI script.
    Expected: 100% referenced files exist.
    Evidence: .sisyphus/evidence/task-3-compat-matrix.txt

  Scenario: Missing contract source is detected
    Tool: Bash
    Steps: Inject a bad path in validation script dry-run.
    Expected: Validation fails and reports unresolved reference.
    Evidence: .sisyphus/evidence/task-3-compat-matrix-error.txt
  ```

  **Commit**: YES | Message: `docs(contracts): freeze external compatibility surface matrix` | Files: `docs/contracts/*`

- [ ] 4. Define Data And Search Architecture For 500k+ Libraries

  **What to do**: Specify canonical storage/query architecture: PostgreSQL for metadata/state, indexed query model for large libraries, and staged index rebuild strategy from legacy datasets.
  **Must NOT do**: Do not mix immediate production cutover with schema redesign experiments.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: irreversible data model decisions.
  - Skills: `[]` — no special skill required.
  - Omitted: `writing` — design needs technical depth over prose only.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 10, 11 | Blocked By: none

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/MediaFileDao.java` — current query hotspot behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SearchService.java` — existing Lucene logic.
  - Pattern: `.sisyphus/evidence/task-2-architecture-map.md` — hotspot inventory.

  **Acceptance Criteria**:
  - [ ] Canonical entities and indexing strategy documented for 500k+ scale.
  - [ ] Migration strategy includes idempotent backfill and resume checkpoints.
  - [ ] Query latency targets defined for browse/search endpoints.

  **QA Scenarios**:
  ```text
  Scenario: Data model migration dry-run works
    Tool: Bash
    Steps: Run schema migration dry-run against empty and seeded databases.
    Expected: No destructive errors; schema version table reflects expected target.
    Evidence: .sisyphus/evidence/task-4-data-search.txt

  Scenario: Backfill resumes after interruption
    Tool: Bash
    Steps: Start backfill, kill process mid-run, restart backfill job.
    Expected: Job resumes from checkpoint without duplicating rows.
    Evidence: .sisyphus/evidence/task-4-data-search-error.txt
  ```

  **Commit**: YES | Message: `feat(data): define scalable metadata and search architecture` | Files: `docs/architecture/data-*`

- [ ] 5. Define Audio Quality And Transcoding Policy

  **What to do**: Establish audio policy with direct-play-first decisions, codec/bitrate ladder for forced transcode paths, and ffmpeg pinning strategy to preserve output consistency.
  **Must NOT do**: Do not set lossy transcoding as default when source/client supports lossless/direct play.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: audio quality commitments are business-critical.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — policy must include edge cases.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 11, 13 | Blocked By: none

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/TranscodingService.java` — existing transcode behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/StreamController.java` — stream path behavior.
  - Pattern: `.sisyphus/evidence/task-4-auth-invariants.md` — auth constraints on stream paths.

  **Acceptance Criteria**:
  - [ ] Direct-play decision matrix is defined by client capability and source format.
  - [ ] Transcode presets include explicit quality thresholds and fallback logic.
  - [ ] Audio verification steps produce reproducible evidence artifacts.

  **QA Scenarios**:
  ```text
  Scenario: Direct play is chosen when client supports source format
    Tool: Bash
    Steps: Request stream for FLAC-capable client profile.
    Expected: Response path indicates original media stream, no transcode process spawn.
    Evidence: .sisyphus/evidence/task-5-audio-policy.txt

  Scenario: Transcode fallback handles unsupported codec
    Tool: Bash
    Steps: Request stream for unsupported client format.
    Expected: ffmpeg transcode starts with pinned preset; no stream crash.
    Evidence: .sisyphus/evidence/task-5-audio-policy-error.txt
  ```

  **Commit**: YES | Message: `feat(audio): define direct-play-first transcoding policy` | Files: `docs/architecture/audio-*`

- [ ] 6. Define Performance And Operability SLO Gates

  **What to do**: Set SLO/SLI thresholds for startup, browse/search latency, stream start latency, scan backlog, transcode queue depth, and rollback duration. Include compose-ready observability baseline.
  **Must NOT do**: Do not accept undefined or non-measurable success metrics.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: gates drive all go/no-go decisions.
  - Skills: `[]` — no special skill required.
  - Omitted: `writing` — requires measurement logic, not only docs.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: 13, 14 | Blocked By: none

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaScannerService.java` — scan workload behavior.
  - Pattern: `.github/workflows/compatibility-gate.yml` — existing CI gate style.
  - Pattern: `.sisyphus/evidence/task-15-modernization-backlog.md` — milestone framing.

  **Acceptance Criteria**:
  - [ ] SLOs map to executable tests (contract, load, parity).
  - [ ] Thresholds include explicit pass/fail values and evidence paths.
  - [ ] Rollback SLO (<60s routing rollback) is defined.

  **QA Scenarios**:
  ```text
  Scenario: Load gate validates 30 concurrent users
    Tool: Bash
    Steps: Run load test script (k6/wrk) with 30 VUs for 10m.
    Expected: Failure rate and p95 remain within defined threshold.
    Evidence: .sisyphus/evidence/task-6-slo-gates.txt

  Scenario: Rollback SLO breach is detected
    Tool: Bash
    Steps: Trigger forced rollback timing test under active load.
    Expected: Test fails if rollback exceeds threshold.
    Evidence: .sisyphus/evidence/task-6-slo-gates-error.txt
  ```

  **Commit**: YES | Message: `feat(ops): define migration SLO and observability gates` | Files: `docs/ops/slo-*`

- [ ] 7. Create Kotlin Spring Boot Module Blueprint

  **What to do**: Define internal module layout (`api-adapter`, `core-domain`, `media-catalog`, `streaming`, `auth`, `jobs`) and package boundaries aligned with compatibility-first migration.
  **Must NOT do**: Do not push business logic into adapter/controller layers.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: module boundaries prevent future coupling.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — structural decision has long-term cost.

  **Parallelization**: Can Parallel: NO | Wave 2 | Blocks: 8, 9, 10, 11 | Blocked By: 1

  **References**:
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/subsonic-servlet.xml` — current controller wiring.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SettingsService.java` — central coupling hotspot.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/CompatibilityEdge.java` — existing edge concept.

  **Acceptance Criteria**:
  - [ ] Every module has clear ownership and allowed dependencies.
  - [ ] Adapter-to-core contracts are explicit and testable.
  - [ ] Anti-corruption layer boundary documented.

  **QA Scenarios**:
  ```text
  Scenario: Architecture lint catches forbidden module imports
    Tool: Bash
    Steps: Run architecture test suite (ArchUnit/Detekt rule set).
    Expected: No forbidden dependency violations.
    Evidence: .sisyphus/evidence/task-7-module-blueprint.txt

  Scenario: Deliberate boundary violation is rejected
    Tool: Bash
    Steps: Introduce temporary forbidden import in dry-run branch.
    Expected: Architecture lint fails with explicit module boundary error.
    Evidence: .sisyphus/evidence/task-7-module-blueprint-error.txt
  ```

  **Commit**: YES | Message: `feat(architecture): define kotlin spring module boundaries` | Files: `docs/architecture/modules-*`

- [ ] 8. Design Unified Compatibility Adapter Layer

  **What to do**: Specify adapter contracts for REST XML envelope parity, Sonos SOAP mapping, WAP route parity, and JSP route handling through compatibility edge.
  **Must NOT do**: Do not allow adapter to alter contract semantics.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: highest compatibility risk concentration.
  - Skills: `[]` — no special skill required.
  - Omitted: `artistry` — prioritizing deterministic behavior over experimentation.

  **Parallelization**: Can Parallel: NO | Wave 2 | Blocks: 12, 15 | Blocked By: 1, 2, 3, 7

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` — behavior source.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SonosService.java` — SOAP mapping source.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/WapController.java` — WAP behavior source.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml` — route entry points.

  **Acceptance Criteria**:
  - [ ] Adapter spec covers all external surfaces in frozen matrix.
  - [ ] Error-code and auth/version handling are parity-locked.
  - [ ] Route-level toggle points and fallback paths are documented.

  **QA Scenarios**:
  ```text
  Scenario: Adapter parity for representative endpoints
    Tool: Bash
    Steps: Replay golden fixtures through legacy and adapter paths.
    Expected: Normalized responses match for status/envelope/error semantics.
    Evidence: .sisyphus/evidence/task-8-adapter-parity.txt

  Scenario: Unsupported route falls back to legacy cleanly
    Tool: Bash
    Steps: Route an unimplemented endpoint to adapter path.
    Expected: Request is delegated to legacy without 5xx.
    Evidence: .sisyphus/evidence/task-8-adapter-parity-error.txt
  ```

  **Commit**: YES | Message: `feat(compat): define unified adapter contracts across surfaces` | Files: `docs/compat/*`

- [ ] 9. Define Auth And Session Migration Contract

  **What to do**: Map Acegi-era behaviors to Spring Security equivalents while preserving dual auth (`p` or `s/t`), role semantics, anonymous route behavior, and failure codes.
  **Must NOT do**: Do not hard-switch auth algorithm semantics in this track.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: security regression risk is high.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — auth contract requires comprehensive mapping.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: 12 | Blocked By: 7

  **References**:
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/applicationContext-security.xml` — current security chain.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java` — REST auth behavior.
  - Pattern: `.sisyphus/evidence/task-4-auth-invariants.md` — captured invariants.

  **Acceptance Criteria**:
  - [ ] Full mapping table from legacy auth/session behavior to new security config.
  - [ ] Session invalidation policy for cutover documented.
  - [ ] Anonymous route and role coverage explicitly verified.

  **QA Scenarios**:
  ```text
  Scenario: Dual auth modes remain valid
    Tool: Bash
    Steps: Call same endpoint with password mode and token mode credentials.
    Expected: Both succeed with equivalent response.
    Evidence: .sisyphus/evidence/task-9-auth-migration.txt

  Scenario: Incorrect token produces legacy-compatible failure
    Tool: Bash
    Steps: Call endpoint with invalid `t` and valid `s`.
    Expected: Error code/message matches legacy NOT_AUTHENTICATED semantics.
    Evidence: .sisyphus/evidence/task-9-auth-migration-error.txt
  ```

  **Commit**: YES | Message: `feat(auth): define compatibility-preserving security migration contract` | Files: `docs/security/*`

- [ ] 10. Define Metadata Migration And Cutover Strategy

  **What to do**: Specify data transfer path from legacy metadata/state to target store with checkpoints, validation queries, and rollback-safe cutover steps.
  **Must NOT do**: Do not require destructive one-way migration with no rollback path.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: data integrity and rollback are critical.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — insufficient for migration safety.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: 12, 15 | Blocked By: 4, 7

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/schema/hsql/` — current schema lineage.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/UserDao.java` — user/state semantics.
  - Pattern: `.sisyphus/evidence/task-15-modernization-backlog.md` — milestone dependencies.

  **Acceptance Criteria**:
  - [ ] Migration plan includes dry-run, validation, and rollback checkpoints.
  - [ ] Data quality assertions defined for users/playlists/stars/bookmarks.
  - [ ] Cutover window and fallback criteria are explicit.

  **QA Scenarios**:
  ```text
  Scenario: Migration dry-run validates row parity
    Tool: Bash
    Steps: Execute migration in dry-run mode and run row-count/hash validation queries.
    Expected: Validation passes for required domain tables.
    Evidence: .sisyphus/evidence/task-10-metadata-migration.txt

  Scenario: Mid-migration interruption recovers safely
    Tool: Bash
    Steps: Interrupt migration process and rerun from checkpoint.
    Expected: Resume works without duplicate or lost records.
    Evidence: .sisyphus/evidence/task-10-metadata-migration-error.txt
  ```

  **Commit**: YES | Message: `feat(data): define migration and rollback-safe cutover strategy` | Files: `docs/migration/data-*`

- [ ] 11. Design Scanner And Indexer Pipeline For Massive Libraries

  **What to do**: Define scanner/indexer worker design with resumable jobs, backpressure controls, resource isolation, and anti-thrashing file-change handling for 500k+ tracks.
  **Must NOT do**: Do not rely on full startup rescans as normal operation.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: scale and performance hinge on scanner/indexer design.
  - Skills: `[]` — no special skill required.
  - Omitted: `writing` — must include operational mechanics.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: 12, 13 | Blocked By: 4, 5, 7

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/MediaScannerService.java` — current scanner pattern.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SearchService.java` — index flow.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/metadata/` — metadata extraction patterns.

  **Acceptance Criteria**:
  - [ ] Initial scan and incremental scan flows are separately defined.
  - [ ] Resume checkpoints and failure recovery logic are explicit.
  - [ ] Queue/backlog thresholds tie to SLO gates.

  **QA Scenarios**:
  ```text
  Scenario: Incremental scan handles file adds/updates/deletes
    Tool: Bash
    Steps: Add, modify, remove sample media files and trigger incremental scan.
    Expected: Index/state reflects changes without full rescan.
    Evidence: .sisyphus/evidence/task-11-scanner-indexer.txt

  Scenario: Scan worker crash resumes from checkpoint
    Tool: Bash
    Steps: Kill scanner during large scan and restart worker.
    Expected: Resume from checkpoint, no restart from zero.
    Evidence: .sisyphus/evidence/task-11-scanner-indexer-error.txt
  ```

  **Commit**: YES | Message: `feat(indexing): define scalable scanner and index pipeline` | Files: `docs/architecture/scanner-*`

- [ ] 12. Define Route-Level Rollout And Rollback Playbook

  **What to do**: Produce route-by-route migration schedule with canary percentages, parity criteria, rollback triggers, and one-command fallback for every migrated slice.
  **Must NOT do**: Do not allow irreversible, all-at-once cutover.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` — Reason: production safety and reversibility.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — high-risk operational design.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: 15 | Blocked By: 1, 2, 8, 9, 10, 11

  **References**:
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/CompatibilityConfig.java` — routing flag model.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/RouteTarget.java` — LEGACY/EXTRACTED target semantics.
  - Pattern: `.sisyphus/evidence/task-14-routing-rollback.md` — existing rollback evidence format.

  **Acceptance Criteria**:
  - [ ] Each route group has promote/hold/rollback criteria.
  - [ ] Rollback path is tested and timed against <60s target.
  - [ ] Legacy parity oracle usage is explicitly bounded by milestones.

  **QA Scenarios**:
  ```text
  Scenario: Canary promote criteria are met before route flip
    Tool: Bash
    Steps: Run parity + load checks for canary routes, then execute flip command.
    Expected: Promotion only proceeds when all checks pass.
    Evidence: .sisyphus/evidence/task-12-rollout-playbook.txt

  Scenario: Emergency rollback under load succeeds
    Tool: Bash
    Steps: Trigger rollback while active traffic is running.
    Expected: Route target returns to legacy within defined SLO.
    Evidence: .sisyphus/evidence/task-12-rollout-playbook-error.txt
  ```

  **Commit**: YES | Message: `feat(rollout): define route-level canary and rollback playbook` | Files: `docs/operations/rollout-*`

- [ ] 13. Build End-To-End Verification Program

  **What to do**: Define automated verification suite combining contract, parity diff, load, audio quality, Unicode path, and failure-injection checks as mandatory migration gates.
  **Must NOT do**: Do not rely on manual spot checks as release gate.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: must integrate multi-dimensional quality gates.
  - Skills: `[]` — no special skill required.
  - Omitted: `playwright` — optional only if UI checks are added later.

  **Parallelization**: Can Parallel: YES | Wave 3 | Blocks: 15 | Blocked By: 3, 5, 6, 11

  **References**:
  - Pattern: `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/` — contract harness baseline.
  - Pattern: `.github/workflows/compatibility-gate.yml` — CI gating pattern.
  - Pattern: `.sisyphus/evidence/task-13-shadow-parity.json` — parity evidence shape.

  **Acceptance Criteria**:
  - [ ] CI gate includes all required verification suites with clear pass/fail.
  - [ ] Evidence artifacts are generated per suite.
  - [ ] Failure injection cases are part of required checks.

  **QA Scenarios**:
  ```text
  Scenario: Full gate passes on parity candidate build
    Tool: Bash
    Steps: Execute full verification pipeline command.
    Expected: All suites pass and evidence artifacts are produced.
    Evidence: .sisyphus/evidence/task-13-verification-program.txt

  Scenario: Injected regression blocks promotion
    Tool: Bash
    Steps: Introduce known contract mismatch in dry-run branch.
    Expected: Pipeline fails and reports exact contract drift.
    Evidence: .sisyphus/evidence/task-13-verification-program-error.txt
  ```

  **Commit**: YES | Message: `feat(qa): define comprehensive migration verification program` | Files: `.github/workflows/*`, `docs/qa/*`

- [ ] 14. Define Milestone Governance And Risk Register

  **What to do**: Create milestone governance with entry/exit criteria, risk scoring, escalation triggers, and explicit out-of-scope controls for this track.
  **Must NOT do**: Do not allow milestone progression on partial evidence.

  **Recommended Agent Profile**:
  - Category: `writing` — Reason: governance clarity and decision traceability.
  - Skills: `[]` — no special skill required.
  - Omitted: `quick` — requires structured completeness.

  **Parallelization**: Can Parallel: YES | Wave 3 | Blocks: 15 | Blocked By: 6

  **References**:
  - Pattern: `.sisyphus/evidence/task-15-modernization-backlog.md` — current milestone structure.
  - Pattern: `.sisyphus/evidence/task-14-routing-rollback.md` — operational risk patterns.
  - Pattern: `.sisyphus/evidence/task-5-future-api-candidates.md` — scope boundary (future-only improvements).

  **Acceptance Criteria**:
  - [ ] Each milestone has measurable entry/exit checks.
  - [ ] Risks have owner, trigger, mitigation, and rollback action.
  - [ ] Future-release-only item policy is explicit.

  **QA Scenarios**:
  ```text
  Scenario: Governance checklist blocks incomplete milestone
    Tool: Bash
    Steps: Run milestone validation script with missing required evidence.
    Expected: Validation fails and reports missing gate.
    Evidence: .sisyphus/evidence/task-14-governance-risk.txt

  Scenario: Scope creep candidate is rejected
    Tool: Bash
    Steps: Propose out-of-scope API behavior change in governance review dry-run.
    Expected: Change is categorized FUTURE_RELEASE_ONLY and blocked from this track.
    Evidence: .sisyphus/evidence/task-14-governance-risk-error.txt
  ```

  **Commit**: YES | Message: `docs(governance): add milestone gates and risk register` | Files: `docs/governance/*`

- [ ] 15. Produce Execution-Ready Implementation Backlog

  **What to do**: Convert architecture decisions into executable implementation backlog with wave assignment, task prompts, dependency edges, acceptance commands, and commit boundaries so `/start-work` can run without ambiguity.
  **Must NOT do**: Do not leave unspecified defaults or unresolved decision points.

  **Recommended Agent Profile**:
  - Category: `deep` — Reason: final synthesis must be decision-complete.
  - Skills: `[]` — no special skill required.
  - Omitted: `unspecified-low` — quality bar is high.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: none | Blocked By: 8, 10, 12, 13, 14

  **References**:
  - Pattern: `.sisyphus/plans/subsonic-modernization-discovery-roadmap.md` — proven plan structure.
  - Pattern: `.sisyphus/plans/rebase-rebuild-subsonic-stack.md` — this architecture plan.
  - Pattern: `.sisyphus/evidence/task-1-baseline-snapshot.md` — evidence naming and content conventions.
  - Pattern: `.sisyphus/evidence/task-15-modernization-backlog.md` — milestone-level evidence conventions.

  **Acceptance Criteria**:
  - [ ] Backlog has no unresolved technical decisions.
  - [ ] Every implementation task includes command-level verification.
  - [ ] Dependency graph is acyclic and wave scheduling is executable.

  **QA Scenarios**:
  ```text
  Scenario: Executor dry-run can parse and dispatch all tasks
    Tool: Bash
    Steps: Run backlog parser/dry-run dispatcher against final plan.
    Expected: 100% tasks parse and dispatch without manual edits.
    Evidence: .sisyphus/evidence/task-15-execution-backlog.txt

  Scenario: Missing dependency is detected before execution
    Tool: Bash
    Steps: Remove one prerequisite edge in dry-run copy and execute validator.
    Expected: Validator fails with explicit dependency error.
    Evidence: .sisyphus/evidence/task-15-execution-backlog-error.txt
  ```

  **Commit**: YES | Message: `docs(plan): produce execution-ready modernization backlog` | Files: `.sisyphus/plans/*`, `.sisyphus/evidence/*`

## Final Verification Wave (4 parallel agents, ALL must APPROVE)
- [ ] F1. Plan Compliance Audit — oracle
- [ ] F2. Code Quality Review — unspecified-high
- [ ] F3. Real Manual QA — unspecified-high (+ playwright if UI)
- [ ] F4. Scope Fidelity Check — deep

## Commit Strategy
- Commit once per completed task with evidence artifact update.
- Conventional format: `type(scope): description`.
- No mixed commits across unrelated tasks/waves.

## Success Criteria
- Migration architecture is decision-complete (no executor ambiguity).
- Compatibility path is reversible at route level with measured rollback.
- Scale/audio priorities are encoded as executable acceptance gates.
- `/start-work` can execute directly without additional user decisions.
