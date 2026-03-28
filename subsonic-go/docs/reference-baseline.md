# Reference Baseline: Java Behavioral Oracle

**Status**: Active  
**Created**: 2026-03-26  
**Purpose**: Defines the authoritative Java sources that serve as the behavioral oracle for the Go rebuild.

---

## Overview

This document identifies the **authoritative Java sources** that the Go rebuild must treat as behavioral references. During the Go implementation, all parity validation must be measured against these sources. No new production logic should be added to the Java stack.

---

## Authoritative Sources by Category

### 1. REST API Behavior

| Source | Path | Responsibility |
|--------|------|----------------|
| `RESTController.java` | `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` | Canonical implementation of all Subsonic REST API endpoints. Handles browse, search, playlists, users, shares, bookmarks, ratings, podcasts, lyrics, jukebox, and admin operations. ~2520 lines defining request/response handling, error codes, and domain serialization. |

**Key Behaviors to Preserve**:
- Request parameter handling (`u`, `p`, `s`, `t`, `v`, `c`)
- Error code assignments and response structure
- ID format expectations for legacy client compatibility
- Pagination, filtering, and sorting semantics

### 2. Streaming and Media Delivery

| Source | Path | Responsibility |
|--------|------|----------------|
| `StreamController.java` | `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/StreamController.java` | Canonical implementation of media streaming, download, HLS, range requests, transcoding integration, and byte-serving. Handles podcast streams, single-file playback, video transcoding settings, and ShoutCast output. ~447 lines. |

**Key Behaviors to Preserve**:
- HTTP range request handling (`Range: bytes=0-1023`)
- Content-Type negotiation based on suffix/format parameters
- Transcoding pipeline integration
- HLS segment generation
- Cover-art and avatar delivery

### 3. Authentication and Authorization

| Source | Path | Responsibility |
|--------|------|----------------|
| `RESTRequestParameterProcessingFilter.java` | `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java` | Canonical auth filter handling `u`/`p` plain text, `s`/`t` token auth, version negotiation, license checks, and error precedence. ~223 lines. |

**Key Behaviors to Preserve**:
- Parameter extraction: `u` (username), `p` (password, hex-encoded with `enc:` prefix), `s` (salt), `t` (token)
- Token validation: `t = md5(password + s)`
- Error precedence: missing params → version mismatch → auth failure → license check
- Pre-authenticated session passthrough

### 4. XML Schema Contract

| Source | Path | Responsibility |
|--------|------|----------------|
| `subsonic-rest-api.xsd` | `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` | Canonical XSD schema defining all Subsonic REST API response types. Version 1.13.0. ~588 lines defining `Response`, `MusicFolders`, `Indexes`, `Directory`, `Child`, `ArtistID3`, `AlbumID3`, error types, and all domain models. |

**Key Behaviors to Preserve**:
- All complex type definitions (Response, MusicFolders, Indexes, etc.)
- Attribute requirements (required vs optional)
- Version format pattern (`\d+\.\d+\.\d+`)
- Response status values (`ok`, `failed`)

### 5. Contract Test Harness

| Source | Path | Responsibility |
|--------|------|----------------|
| `RestGoldenFixtureTest.java` | `subsonic-main/src/test/java/net/sourceforge/subsonic/contract/RestGoldenFixtureTest.java` | Existing contract harness validating REST responses against golden fixtures. Establishes the fixture pattern for parity testing. ~324 lines. |
| Contract Fixtures | `subsonic-main/src/test/resources/contract-fixtures/rest/*.xml` | Golden XML response fixtures for: ping, getMusicFolders, getIndexes, getMusicDirectory, getGenres, getLicense, auth-failure. |

**Available Fixtures**:
- `ping-response.xml` - Health check response
- `getMusicFolders-response.xml` - Music folder listing
- `getIndexes-response.xml` - Artist/album index structure
- `getMusicDirectory-response.xml` - Directory contents
- `getGenres-response.xml` - Genre listing
- `getLicense-response.xml` - License info
- `auth-failure-response.xml` - Authentication error response

### 6. UI Surface (Legacy JSP)

| Source | Path | Responsibility |
|--------|------|----------------|
| JSP Pages | `subsonic-main/src/main/webapp/WEB-INF/jsp/*.jsp` | 69 JSP files defining the legacy web UI. Key pages include: `home.jsp`, `left.jsp`, `albumMain.jsp`, `artistMain.jsp`, `playQueue.jsp`, `playlist.jsp`, `search.jsp`, `settings.jsp`, `userSettings.jsp`, `help.jsp`. |
| `web.xml` | `subsonic-main/src/main/webapp/WEB-INF/web.xml` | Servlet/route configuration defining endpoint families and security constraints. |

**Key UI Areas to Replace**:
- Home and navigation (`home.jsp`, `left.jsp`, `index.jsp`)
- Library browsing (`albumMain.jsp`, `artistMain.jsp`, `coverArt.jsp`)
- Playback (`playQueue.jsp`, `videoPlayer.jsp`)
- Playlists (`playlist.jsp`, `importPlaylist.jsp`)
- Search (`search.jsp`)
- User/Admin (`userSettings.jsp`, `generalSettings.jsp`, `advancedSettings.jsp`)
- Shares (`createShare.jsp`)

### 7. CI/CD Behavior

| Source | Path | Responsibility |
|--------|------|----------------|
| `compatibility-gate.yml` | `.github/workflows/compatibility-gate.yml` | CI workflow defining the compatibility gate that must pass before merge. Establishes test execution patterns and validation requirements. |

---

## Strangler Fig Artifacts: Disposition

The following artifacts were created as part of a Kotlin/Spring strangler fig migration that is now **superseded**. The Go rebuild does not use these patterns. They are classified as follows:

### 1. CompatibilityEdge.java

| Property | Value |
|----------|-------|
| **Path** | `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/CompatibilityEdge.java` |
| **Purpose** | Strangler fig routing layer that delegates between LEGACY (RESTController) and EXTRACTED handlers based on configuration. |
| **Disposition** | `reference-only` |
| **Rationale** | The Go rebuild does not need incremental routing logic. Go will implement endpoints directly with full parity validation. This file serves only as a reference for understanding the legacy endpoint signatures. |

### 2. RoutingFlag.java

| Property | Value |
|----------|-------|
| **Path** | `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/RoutingFlag.java` |
| **Purpose** | Feature flag wrapper for controlling route targeting (LEGACY vs EXTRACTED) with rollback support. |
| **Disposition** | `remove-before-cutover` |
| **Rationale** | Runtime routing control is not needed for the Go rebuild. This class adds no value to the Go implementation and should be removed before final cutover to avoid confusion. |

### 3. MusicFoldersService.java

| Property | Value |
|----------|-------|
| **Path** | `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/MusicFoldersService.java` |
| **Purpose** | Extracted handler for `getMusicFolders` endpoint, demonstrating the strangler fig extraction pattern. |
| **Disposition** | `preserve-for-fixtures` |
| **Rationale** | This file demonstrates the expected response shape for `getMusicFolders`. The Go implementation should produce equivalent XML. Keep as a reference for fixture generation, but do not extend with new production logic. |

### 4. ShadowParityRunner.java.bak

| Property | Value |
|----------|-------|
| **Path** | `subsonic-main/src/test/java/net/sourceforge/subsonic/compat/ShadowParityRunner.java.bak` |
| **Purpose** | Shadow testing harness that compared LEGACY vs EXTRACTED handler outputs for parity validation. Already renamed to `.bak`. |
| **Disposition** | `reference-only` |
| **Rationale** | The shadow testing pattern is useful for understanding parity validation strategy. The Go rebuild should implement similar comparison logic but against Java fixtures rather than live Java handlers. The `.bak` extension indicates this is already archived. |

---

## Usage Guidelines

### For Go Implementation

1. **API Endpoints**: Read `RESTController.java` to understand exact parameter handling, response shapes, and error codes. Validate against XSD schema.

2. **Streaming**: Read `StreamController.java` for range handling, transcoding integration, and content-type negotiation.

3. **Auth**: Read `RESTRequestParameterProcessingFilter.java` for auth flow precedence and token validation.

4. **Validation**: Use `subsonic-rest-api.xsd` to validate all XML responses. Extend golden fixtures in `contract-fixtures/rest/` for comprehensive parity testing.

5. **UI Reference**: JSP files show user flows and feature areas. The new React UI must cover these journeys.

### What NOT to Do

- **Do not** add new production logic to Java files
- **Do not** extend `CompatibilityEdge`, `RoutingFlag`, or `MusicFoldersService`
- **Do not** modify the XSD schema
- **Do not** assume Java behavior without verification against these sources

---

## Evidence

QA verification commands:

```bash
# Verify baseline lists all required sources
grep -c "RESTController" subsonic-go/docs/reference-baseline.md
grep -c "StreamController" subsonic-go/docs/reference-baseline.md
grep -c "RESTRequestParameterProcessingFilter" subsonic-go/docs/reference-baseline.md
grep -c "RestGoldenFixtureTest" subsonic-go/docs/reference-baseline.md
grep -c "subsonic-rest-api.xsd" subsonic-go/docs/reference-baseline.md

# Verify strangler artifact dispositions
grep "CompatibilityEdge" subsonic-go/docs/reference-baseline.md
grep "RoutingFlag" subsonic-go/docs/reference-baseline.md
grep "MusicFoldersService" subsonic-go/docs/reference-baseline.md
grep "ShadowParityRunner" subsonic-go/docs/reference-baseline.md
```

---

## References

- ADR: [0001-java-reference-boundary.md](./adr/0001-java-reference-boundary.md)
- Plan: `.sisyphus/plans/go-modernization-roadmap.md`
