# Modernization Backlog with Milestone Gates

**Generated:** 2026-02-28
**Status:** Milestone 1 Complete
**Plan:** subsonic-modernization-discovery-roadmap

---

## Milestone Gates

This backlog organizes modernization work into sequential milestones with explicit gates. Each milestone must pass its exit criteria before the next can begin.

---

## Milestone 1: Discovery & Foundation (COMPLETE)

**Status:** COMPLETE
**Completion Date:** 2026-02-28

### Scope
Tasks 1-14 establishing the compatibility safety net and first extraction.

### Completed Deliverables

| Task | Deliverable | Evidence |
|------|-------------|----------|
| Task 1 | Baseline verification snapshot | `task-1-baseline-snapshot.md` |
| Task 2 | Architecture map with hotspots | `task-2-architecture-map.md` |
| Task 3 | Contract inventory (REST/SOAP/WAP) | `task-3-contract-inventory.md` |
| Task 4 | Auth invariants documented | `task-4-auth-invariants.md` |
| Task 5 | Future API candidates register | `task-5-future-api-candidates.md` |
| Task 6 | Contract test harness framework | `task-6-contract-harness.txt` |
| Task 7 | REST golden fixtures | `task-7-rest-golden.txt` |
| Task 8 | Sonos/WAP golden fixtures | `task-8-sonos-wap-golden.txt` |
| Task 9 | Auth/version contract tests | `task-9-auth-version-contract.txt` |
| Task 10 | CI compatibility gate workflow | `task-10-ci-gate.txt` |
| Task 11 | CompatibilityEdge pass-through | `task-11-compat-edge-pass-through.txt` |
| Task 12 | First extraction (getMusicFolders) | `task-12-readonly-extraction.txt` |
| Task 13 | Shadow parity runner | `task-13-shadow-parity.json` |
| Task 14 | Routing flag & rollback | `task-14-routing-rollback.md` |

### Exit Criteria (All Met)

- [x] Architecture map identifies hotspots (RESTController 2520 lines, SettingsService 605 refs)
- [x] Contract inventory documents all external surfaces (~65 REST, 26 SOAP, 8 WAP, 50+ Web UI)
- [x] Auth invariants documented (dual-mode auth, token calculation, version rules)
- [x] Contract test harness created with golden fixtures
- [x] CI workflow gates on contract tests (`*Contract*` pattern)
- [x] Strangler fig infrastructure in place (CompatibilityEdge, RouteTarget, CompatibilityConfig)
- [x] First read-only endpoint extracted (getMusicFolders)
- [x] One-step rollback procedure documented and tested

### Risk Level: LOW
All infrastructure is additive. Default behavior is pure pass-through with no behavior change.

---

## Milestone 2: Additional Read-Only Extractions (IN PROGRESS)

**Status:** IN PROGRESS
**Started:** 2026-03-26
**Dependencies:** Milestone 1 (COMPLETE)

### Extracted Endpoints (Current Progress)

| Priority | Endpoint | Status | Service Class |
|----------|----------|--------|---------------|
| 1 | `ping` | ✅ COMPLETE | `PingService.java` |
| 2 | `getLicense` | ✅ COMPLETE | `LicenseService.java` |
| 3 | `getGenres` | ✅ COMPLETE | `GenresService.java` |
| 4 | `getMusicDirectory` | 🔄 IN PROGRESS | - |
| 5 | `getIndexes` | 🔄 IN PROGRESS | - |
| 6 | `getArtists` | PENDING | - |
| 7 | `getArtist` | PENDING | - |
| 8 | `getAlbum` | PENDING | - |
| 9 | `getSong` | PENDING | - |
| 10 | `getVideos` | PENDING | - |
| 11 | `getNowPlaying` | PENDING | - |
| 12 | `getPlaylists` | PENDING | - |
| 13 | `getPlaylist` | PENDING | - |
| 14 | `getStarred` | PENDING | - |
| 15 | `getStarred2` | PENDING | - |

### Scope
Extract additional read-only endpoints from RESTController using the Strangler Fig pattern established in Task 12.

### Candidate Endpoints (Priority Order)

| Priority | Endpoint | Complexity | Rationale |
|----------|----------|------------|-----------|
| 1 | `ping` | LOW | Simplest endpoint, validates extraction pattern |
| 2 | `getLicense` | LOW | No dependencies beyond auth check |
| 3 | `getGenres` | LOW | Single service dependency |
| 4 | `getMusicDirectory` | MEDIUM | Core browsing, MediaFileService |
| 5 | `getIndexes` | MEDIUM | Core browsing, MusicIndexService |
| 6 | `getArtists` | MEDIUM | ID3 browsing, multiple DAOs |
| 7 | `getArtist` | MEDIUM | ID3 browsing |
| 8 | `getAlbum` | MEDIUM | ID3 browsing |
| 9 | `getSong` | LOW | Single entity lookup |
| 10 | `getVideos` | LOW | Simple list |
| 11 | `getNowPlaying` | LOW | Status endpoint |
| 12 | `getPlaylists` | LOW | List operation |
| 13 | `getPlaylist` | MEDIUM | Single playlist with songs |
| 14 | `getStarred` | MEDIUM | Multiple entity types |
| 15 | `getStarred2` | MEDIUM | ID3 version |

### Dependencies

- [x] Milestone 1 complete (CompatibilityEdge infrastructure)
- [x] Shadow parity runner available
- [x] Rollback procedure documented
- [ ] Build environment configured (Java 8 + JAXB)

### Risk Level: LOW
- Each extraction is independent
- Default routing remains LEGACY
- One-step rollback per endpoint
- Contract tests gate each extraction

### Exit Criteria

- [ ] At least 5 read-only endpoints extracted (3/5 complete: ping, getLicense, getGenres)
- [ ] All extracted endpoints pass contract tests
- [ ] Shadow parity reports clean for all extractions
- [ ] CI workflow passes with all extractions enabled
- [ ] Rollback verified for each extracted endpoint

### Rollback Strategy

Per-endpoint rollback via `RoutingFlag.rollback(endpointName)`:
```java
compatibilityConfig.getRoutingFlag().rollback("getMusicFolders");
compatibilityConfig.getRoutingFlag().rollback("ping");
// ... etc
```

Global rollback: `compatibilityConfig.getRoutingFlag().rollbackAll()`

### Estimated Effort
- Per endpoint: 2-4 hours (copy pattern from Task 12)
- Total for 15 candidates: 30-60 hours
- Including tests and verification: 60-80 hours

---

## Milestone 3: Write Endpoint Extractions

**Status:** PENDING
**Dependencies:** Milestone 2 (at least 5 read-only extractions stable)

### Scope
Extract write/mutating endpoints from RESTController. Higher risk due to state changes.

### Candidate Endpoints (Priority Order)

| Priority | Endpoint | Complexity | Risk | Rationale |
|----------|----------|------------|------|-----------|
| 1 | `star` | MEDIUM | MEDIUM | State change, single entity |
| 2 | `unstar` | MEDIUM | MEDIUM | State change, single entity |
| 3 | `setRating` | MEDIUM | MEDIUM | State change, 1-5 rating |
| 4 | `scrobble` | MEDIUM | MEDIUM | Last.fm integration |
| 5 | `createBookmark` | MEDIUM | MEDIUM | User state |
| 6 | `deleteBookmark` | LOW | LOW | User state removal |
| 7 | `createPlaylist` | MEDIUM | MEDIUM | Creates new entity |
| 8 | `updatePlaylist` | HIGH | HIGH | Modifies existing entity |
| 9 | `deletePlaylist` | LOW | MEDIUM | Removes entity |
| 10 | `createShare` | MEDIUM | MEDIUM | Creates share link |
| 11 | `updateShare` | MEDIUM | MEDIUM | Modifies share |
| 12 | `deleteShare` | LOW | LOW | Removes share |
| 13 | `createUser` | HIGH | HIGH | Admin operation |
| 14 | `updateUser` | HIGH | HIGH | Admin operation |
| 15 | `deleteUser` | HIGH | HIGH | Admin operation |

### Dependencies

- [ ] Milestone 2 complete with stable read-only extractions
- [ ] Write operation rollback tested
- [ ] Database transaction boundaries understood
- [ ] Error handling parity verified

### Risk Level: MEDIUM
- State mutations require careful testing
- Database consistency must be preserved
- Error handling must match legacy exactly

### Exit Criteria

- [ ] At least 3 write endpoints extracted
- [ ] All extracted endpoints pass contract tests
- [ ] Shadow parity reports clean for all extractions
- [ ] Error responses match legacy exactly (code + message)
- [ ] Rollback does not leave inconsistent state
- [ ] CI workflow passes with all extractions enabled

### Rollback Strategy

Same per-endpoint rollback as Milestone 2. Additional considerations:
- Write operations may have committed transactions before rollback is triggered
- Rollback reverts routing, not data changes
- Consider idempotent handlers where possible

### Estimated Effort
- Per endpoint: 4-8 hours (higher complexity than read-only)
- Total for 15 candidates: 60-120 hours
- Including tests and verification: 100-150 hours

---

## Milestone 4: Framework Modernization

**Status:** PENDING
**Dependencies:** Milestone 3 (write extractions stable)

### Scope
Upgrade core frameworks while maintaining backward compatibility.

### Sub-Milestones

#### 4.1 Spring Framework Upgrade

| From | To | Risk | Notes |
|------|-----|------|-------|
| Spring 2.5.6 | Spring 5.x | HIGH | Major API changes |
| Acegi Security 1.0.5 | Spring Security 5.x | HIGH | Complete security rewrite |
| JSP | JSP (maintain) | LOW | No change required |

#### 4.2 Java Version Upgrade

| From | To | Risk | Notes |
|------|-----|------|-------|
| Java 1.6 | Java 11 LTS | MEDIUM | JAXB externalized |
| Java 11 | Java 17 LTS | LOW | Standard upgrade path |

#### 4.3 Build System Modernization

| Component | Change | Risk |
|-----------|--------|------|
| Maven plugins | Update to latest | LOW |
| HTTP repositories | Migrate to HTTPS | LOW |
| JAXB generation | External JAXB deps | MEDIUM |

### Dependencies

- [ ] Milestone 3 complete
- [ ] All extracted handlers isolated from legacy Spring patterns
- [ ] CompatibilityEdge handles framework differences

### Risk Level: HIGH
- Spring 2.x to 5.x is a major version jump
- Acegi to Spring Security is a complete rewrite
- XML configuration patterns have changed
- Bean lifecycle differences

### Exit Criteria

- [ ] Application starts on Java 17
- [ ] All existing tests pass
- [ ] All contract tests pass
- [ ] REST API responses unchanged
- [ ] Sonos SOAP responses unchanged
- [ ] WAP interface functional
- [ ] Web UI functional

### Rollback Strategy

Git branch-based rollback:
1. Create branch before framework upgrade
2. If issues found, revert to pre-upgrade branch
3. Extracted handlers may need adjustment for new framework

### Estimated Effort
- Spring upgrade: 80-120 hours
- Java upgrade: 20-40 hours
- Build system: 10-20 hours
- Testing and verification: 40-60 hours
- **Total: 150-240 hours**

---

## Milestone 5: Infrastructure Modernization

**Status:** PENDING
**Dependencies:** Milestone 4 (framework upgrade stable)

### Scope
Modernize infrastructure components without breaking external interfaces.

### Sub-Milestones

#### 5.1 Database Modernization

| Component | Current | Target | Risk |
|-----------|---------|--------|------|
| Database | HSQLDB | HSQLDB (maintain) | N/A |
| Schema migrations | 20 versions | Consolidated | MEDIUM |
| Connection pool | DBCP | HikariCP | LOW |

#### 5.2 Caching Modernization

| Component | Current | Target | Risk |
|-----------|---------|--------|------|
| Cache provider | Ehcache 1.x | Ehcache 3.x | MEDIUM |
| Cache config | XML | Programmatic | LOW |

#### 5.3 Logging Modernization

| Component | Current | Target | Risk |
|-----------|---------|--------|------|
| Logging | Log4j 1.x | SLF4J + Logback | LOW |

#### 5.4 Monitoring & Observability

| Component | Current | Target | Risk |
|-----------|---------|--------|------|
| Health checks | None | Spring Actuator | LOW |
| Metrics | None | Micrometer | LOW |
| Tracing | None | OpenTelemetry | MEDIUM |

### Dependencies

- [ ] Milestone 4 complete (Spring 5.x)
- [ ] Java 17 runtime
- [ ] All extracted handlers use modern patterns

### Risk Level: MEDIUM
- Infrastructure changes are mostly internal
- External interfaces unchanged
- Performance testing required

### Exit Criteria

- [ ] Application starts successfully
- [ ] All existing tests pass
- [ ] All contract tests pass
- [ ] Performance meets or exceeds baseline
- [ ] Health endpoint responds
- [ ] Metrics endpoint responds

### Rollback Strategy

Configuration-based rollback for most changes:
- Cache config can be reverted
- Connection pool config can be reverted
- Logging config can be reverted

### Estimated Effort
- Database: 20-40 hours
- Caching: 20-30 hours
- Logging: 10-20 hours
- Monitoring: 30-50 hours
- Testing: 40-60 hours
- **Total: 120-200 hours**

---

## Summary Table

| Milestone | Status | Risk | Effort | Dependencies |
|-----------|--------|------|--------|--------------|
| 1. Discovery & Foundation | COMPLETE | LOW | Done | None |
| 2. Read-Only Extractions | PENDING | LOW | 60-80h | M1 |
| 3. Write Extractions | PENDING | MEDIUM | 100-150h | M2 |
| 4. Framework Modernization | PENDING | HIGH | 150-240h | M3 |
| 5. Infrastructure Modernization | PENDING | MEDIUM | 120-200h | M4 |
| **Total Remaining** | - | - | **430-670h** | - |

---

## Risk Classification

| Level | Definition | Mitigation |
|-------|------------|------------|
| **LOW** | Internal changes, additive features, no client updates | Standard testing |
| **MEDIUM** | Client cooperation beneficial, may require configuration | Extended testing, staged rollout |
| **HIGH** | Breaking changes possible, client updates may be required | Parallel running, extensive testing |
| **CRITICAL** | Architectural changes with potential for major disruption | Full regression suite, staged rollout, fallback plan |

---

## Rollback Procedures Summary

### Per-Endpoint Rollback (Milestones 2-3)
```java
// Single endpoint
compatibilityConfig.getRoutingFlag().rollback("endpointName");

// All endpoints
compatibilityConfig.getRoutingFlag().rollbackAll();
```
- **Takes effect:** Immediately
- **Restart required:** No
- **Safe/Idempotent:** Yes

### Framework/Infrastructure Rollback (Milestones 4-5)
```bash
# Git-based rollback
git revert <commit-sha>
# or
git checkout <pre-upgrade-branch>
```
- **Takes effect:** After redeploy
- **Restart required:** Yes
- **Data considerations:** None for framework changes

---

## Future API Improvements (Deferred)

**Classification:** `FUTURE_RELEASE_ONLY`

The following improvements are documented for potential far-future releases. They are explicitly **out of scope** for the current modernization track and must not be actioned.

**Source:** Task 5 - Future API Candidates Register (`task-5-future-api-candidates.md`)

### Deferred Categories

| Category | Candidates | Breaking Changes | Priority for Future |
|----------|------------|------------------|---------------------|
| Authentication | 3 | 2 | High (security) |
| API Versioning | 3 | 1 | Medium |
| Response Format | 4 | 0 | Medium |
| Error Handling | 3 | 0 | Low |
| Performance | 4 | 0 | Medium |
| Security | 4 | 2 | High |
| API Surface | 4 | 1 | Medium |
| Client Compatibility | 3 | 0 | Low |
| **Total** | **28** | **6** | - |

### High-Impact Deferred Items

All items below are tagged `FUTURE_RELEASE_ONLY` and must not be implemented in current track:

#### Authentication Modernization
- Password hashing upgrade (MD5 → bcrypt/argon2)
- Token-based auth modernization (MD5 → JWT/OAuth 2.0)
- OAuth 2.0 / JWT support

#### Security Improvements
- HTTPS enforcement with HSTS
- Anonymous route authentication (signed URLs)
- Session token revocation
- Remember-me token security

#### Performance Optimizations
- Native JSON response support
- Response streaming for large collections
- WebSocket support for real-time updates
- Cursor-based pagination

#### API Surface Improvements
- RESTController decomposition (2520 lines → focused controllers)
- Batch operations
- ID format standardization
- OpenAPI specification

### Constraint Reminder

Per plan constraints:
1. "If we do come up with ways the API/remote clients can be improved, we note them, but only for a POTENTIAL far future release."
2. "No breaking API or client behavior changes in this modernization track."
3. "No release of deferred API improvements from the far-future candidate list."

**Full candidate details:** See `task-5-future-api-candidates.md` for all 28 deferred improvements with impact analysis and migration risk assessment.

---

## Verification

```bash
# Verify Milestone Gates section exists
grep -n "Milestone Gates" .sisyphus/evidence/task-15-modernization-backlog.md

# Verify Future API Improvements section exists
grep -n "Future API Improvements" .sisyphus/evidence/task-15-modernization-backlog.md

# Verify FUTURE_RELEASE_ONLY tags
grep -n "FUTURE_RELEASE_ONLY" .sisyphus/evidence/task-15-modernization-backlog.md
```

---

## Document Status

| Attribute | Value |
|-----------|-------|
| **Status** | Complete |
| **Current Milestone** | 1 (COMPLETE) |
| **Next Milestone** | 2 (Read-Only Extractions) |
| **Remaining Effort** | 430-670 hours |
| **FUTURE_RELEASE_ONLY Compliance** | All deferred items tagged |
