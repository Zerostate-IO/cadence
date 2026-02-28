# Deferred API/Client Improvements Register

**Generated:** 2026-02-28
**Classification:** FUTURE_RELEASE_ONLY
**Evidence Sources:** task-2-architecture-map.md, task-3-contract-inventory.md, subsonic-rest-api.xsd, RESTController.java

---

## Out of Scope for Current Track

**CRITICAL:** All improvements documented below are explicitly deferred to a potential far future release. The current modernization track maintains strict backward compatibility with no breaking API or client behavior changes.

Per plan constraints:
1. "If we do come up with ways the API/remote clients can be improved, we note them, but only for a POTENTIAL far future release."
2. "No breaking API or client behavior changes in this modernization track."
3. "No release of deferred API improvements from the far-future candidate list."

---

## 1. Authentication Modernization

### 1.1 Password Hashing Upgrade
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | MD5 hash of plaintext password stored in database |
| **Rationale** | MD5 is cryptographically broken and unsuitable for password storage. Modern standards require adaptive hashing (bcrypt, scrypt, argon2) with proper salt per-user. |
| **Expected Impact** | **High security improvement.** Protects against rainbow table attacks, credential stuffing, and hash collision exploits. Aligns with OWASP password storage guidelines. |
| **Migration Risk** | **HIGH.** Requires password reset for all users OR migration path with dual verification during transition. Client applications may need updates if they cache credentials. |
| **Breaking Change** | Yes - requires new password storage format, existing tokens invalid after migration |
| **Affected Endpoints** | All authenticated REST endpoints, `/rest/changePassword.view`, user management |

### 1.2 Token-Based Authentication Modernization
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Token = `md5(storedPassword + salt)`, effectively double-MD5 |
| **Rationale** | Current token scheme is vulnerable because it uses MD5 and depends on stored password hash. Modern APIs use JWT or OAuth 2.0 with proper signature algorithms. |
| **Expected Impact** | **High security improvement.** Stateless authentication, proper token expiration, revocation support, and industry-standard security. |
| **Migration Risk** | **HIGH.** All clients would need to implement new auth flow. Backward compatibility would require supporting both old and new schemes simultaneously. |
| **Breaking Change** | Yes - clients must update auth implementation |
| **Affected Endpoints** | All `/rest/*` endpoints accept auth parameters |

### 1.3 OAuth 2.0 / JWT Support
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | No OAuth/JWT support; only password or simple token auth |
| **Rationale** | Modern third-party integrations require OAuth 2.0 authorization flows. JWT enables stateless authentication and better mobile app support. |
| **Expected Impact** | **Enables new use cases.** Third-party app ecosystem, social login integration, enterprise SSO via OIDC. |
| **Migration Risk** | **HIGH.** Major architectural change. Requires authorization server, scope management, and client registration system. |
| **Breaking Change** | No (additive), but complex to implement alongside existing auth |
| **Affected Components** | New endpoints for OAuth flows, token management |

---

## 2. API Versioning Improvements

### 2.1 Semantic Versioning with Deprecation Policy
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Version 1.13.0 with strict major/minor compatibility check. No deprecation mechanism. |
| **Rationale** | Current versioning is rigid with no graceful deprecation path. A proper semver approach with deprecation headers and sunset periods would enable controlled evolution. |
| **Expected Impact** | **Improved API governance.** Clear migration paths for clients, ability to sunset deprecated features gracefully. |
| **Migration Risk** | **MEDIUM.** Requires client cooperation. Deprecation notices need client-side handling. |
| **Breaking Change** | No, if implemented as additive |
| **Affected Endpoints** | All `/rest/*` responses would include deprecation headers |

### 2.2 API Version in URL Path
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Version sent as `v` parameter in every request |
| **Rationale** | URL-based versioning (e.g., `/rest/v2/...`) is cleaner and enables running multiple API versions side-by-side. Query parameter versioning is non-standard. |
| **Expected Impact** | **Better API design.** Cleaner URLs, better caching, standard practice alignment. |
| **Migration Risk** | **HIGH.** All client URLs would need updating. Requires URL routing changes. |
| **Breaking Change** | Yes - all endpoints would have new URL structure |
| **Affected Endpoints** | All `/rest/*` endpoints |

### 2.3 Version Negotiation via Accept Header
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Version parameter required on every request |
| **Rationale** | HTTP content negotiation is the RESTful standard for API versioning. Accept headers allow version selection without URL or parameter changes. |
| **Expected Impact** | **RESTful compliance.** More flexible versioning, better HTTP semantics. |
| **Migration Risk** | **MEDIUM.** Clients need to set Accept header; some may not support custom headers. |
| **Breaking Change** | No, if implemented as alternative to `v` parameter |
| **Affected Endpoints** | All `/rest/*` endpoints |

---

## 3. Response Format Enhancements

### 3.1 Native JSON Response Support
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | XML-only responses via JAXB serialization |
| **Rationale** | Modern APIs default to JSON. Most Subsonic clients already parse XML but JSON is more efficient, smaller payload, and ubiquitous in modern development. |
| **Expected Impact** | **Performance and developer experience.** Smaller response sizes, faster parsing, better mobile performance. |
| **Migration Risk** | **MEDIUM.** Clients must implement JSON parsing. Schema must be defined for JSON format. |
| **Breaking Change** | No, if implemented as alternative format via `format=json` or Accept header |
| **Affected Endpoints** | All `/rest/*` endpoints |

### 3.2 Cursor-Based Pagination
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Offset-based pagination (`offset`, `size` parameters) |
| **Rationale** | Offset pagination has consistency issues with changing data. Cursor-based pagination is more reliable for large datasets and real-time updates. |
| **Expected Impact** | **Data consistency.** No duplicate or missing items on page boundaries when data changes during pagination. |
| **Migration Risk** | **MEDIUM.** Requires client updates. Server must track cursors. |
| **Breaking Change** | No, if implemented as alternative pagination mode |
| **Affected Endpoints** | `/rest/getAlbumList.view`, `/rest/getAlbumList2.view`, `/rest/search2.view`, `/rest/search3.view`, `/rest/getSongsByGenre.view`, `/rest/getRandomSongs.view` |

### 3.3 Response Compression and ETags
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Limited caching support; no ETag implementation |
| **Rationale** | ETags and conditional requests (If-None-Match, If-Modified-Since) reduce bandwidth and server load for unchanged data. |
| **Expected Impact** | **Performance improvement.** Reduced bandwidth, faster client response times, lower server load. |
| **Migration Risk** | **LOW.** HTTP standard, transparent to clients that don't support it. |
| **Breaking Change** | No |
| **Affected Endpoints** | All read-only GET endpoints |

### 3.4 Field Selection (Sparse Fieldsets)
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Full entity returned on every request |
| **Rationale** | Clients often need only a subset of fields. Field selection parameters (e.g., `fields=id,title,artist`) reduce payload size and improve performance. |
| **Expected Impact** | **Bandwidth reduction.** Especially valuable for mobile clients and slow connections. |
| **Migration Risk** | **MEDIUM.** Server-side field filtering implementation required. |
| **Breaking Change** | No, additive feature |
| **Affected Endpoints** | All endpoints returning Child, AlbumID3, ArtistID3, etc. |

---

## 4. Error Handling Standardization

### 4.1 Structured Error Codes with Hierarchy
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | 8 error codes (0-70) with flat structure |
| **Rationale** | Current error codes are limited and don't provide enough granularity for client error handling. A hierarchical error code system would improve debugging and user feedback. |
| **Expected Impact** | **Better error handling.** Clients can provide more specific error messages and recovery suggestions. |
| **Migration Risk** | **LOW to MEDIUM.** New codes are additive; existing codes remain for compatibility. |
| **Breaking Change** | No, if existing codes preserved |
| **Affected Endpoints** | Error responses across all `/rest/*` endpoints |

### 4.2 Error Response with Request ID
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Error responses have code and message only |
| **Rationale** | Request IDs enable log correlation for debugging and support. Critical for production troubleshooting. |
| **Expected Impact** | **Improved support.** Easier bug reproduction and log analysis. |
| **Migration Risk** | **LOW.** Additive field. |
| **Breaking Change** | No |
| **Affected Endpoints** | All error responses |

### 4.3 Retry-After Headers for Rate Limiting
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | No rate limiting implementation |
| **Rationale** | API abuse protection requires rate limiting. Standard HTTP Retry-After header informs clients when to retry. |
| **Expected Impact** | **Abuse prevention.** Protects server from denial of service and abuse. |
| **Migration Risk** | **MEDIUM.** Requires rate limiting infrastructure. Clients should handle 429 responses. |
| **Breaking Change** | No, but clients may see new 429 responses |
| **Affected Endpoints** | All `/rest/*` endpoints |

---

## 5. Performance Optimizations

### 5.1 Response Streaming for Large Collections
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Full response built in memory before sending |
| **Rationale** | Large libraries with thousands of songs cause memory pressure. Streaming responses reduce memory footprint and improve response time to first byte. |
| **Expected Impact** | **Memory efficiency.** Lower server memory usage, faster initial response. |
| **Migration Risk** | **MEDIUM.** Requires architectural change in response serialization. |
| **Breaking Change** | No, transparent to clients |
| **Affected Endpoints** | `/rest/getIndexes.view`, `/rest/getArtists.view`, `/rest/getAlbumList.view`, large playlist responses |

### 5.2 Database Query Optimization Hooks
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | N+1 query patterns in several endpoints |
| **Rationale** | Endpoints like `getStarred` and `getAlbumList` may issue multiple queries per item. Batch fetching and query optimization would improve performance. |
| **Expected Impact** | **Query performance.** Reduced database load, faster response times. |
| **Migration Risk** | **LOW.** Internal optimization, no API change. |
| **Breaking Change** | No |
| **Affected Endpoints** | Complex list endpoints |

### 5.3 HTTP/2 Support
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | HTTP/1.1 only (servlet container limitation) |
| **Rationale** | HTTP/2 provides multiplexing, header compression, and server push. Mobile clients benefit significantly from reduced connection overhead. |
| **Expected Impact** | **Network efficiency.** Reduced latency, better connection utilization. |
| **Migration Risk** | **MEDIUM.** Requires servlet container upgrade or frontend proxy. |
| **Breaking Change** | No, protocol negotiation is transparent |
| **Affected Components** | Servlet container configuration, potential reverse proxy addition |

### 5.4 WebSocket Support for Real-Time Updates
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Polling required for now playing, chat, play queue updates |
| **Rationale** | Real-time features (chat, now playing, play queue sync) currently require polling. WebSocket would enable push updates with lower latency and server load. |
| **Expected Impact** | **Real-time UX.** Instant updates, reduced polling overhead. |
| **Migration Risk** | **HIGH.** New transport layer, client WebSocket implementation required. |
| **Breaking Change** | No, additive feature |
| **Affected Endpoints** | `/rest/getNowPlaying.view`, `/rest/getChatMessages.view`, `/rest/getPlayQueue.view` |

---

## 6. Security Improvements

### 6.1 HTTPS Enforcement
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | HTTP supported; HTTPS optional per deployment |
| **Rationale** | Credentials and media stream over HTTP are vulnerable to interception. HTTPS should be mandatory with HSTS. |
| **Expected Impact** | **Transport security.** Protection against MITM attacks, credential theft. |
| **Migration Risk** | **MEDIUM.** Requires SSL certificates, may break clients with self-signed cert handling. |
| **Breaking Change** | Potentially, for clients that don't support HTTPS or custom certificate stores |
| **Affected Components** | Server configuration, all endpoints |

### 6.2 Anonymous Route Authentication
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | `/stream/**`, `/share/**`, `/coverArt.view` accessible without auth |
| **Rationale** | Anonymous media access via share links and stream endpoints may expose media to unauthorized access. Signed URLs with expiration would improve security while preserving share functionality. |
| **Expected Impact** | **Access control.** Media accessible only via time-limited signed URLs. |
| **Migration Risk** | **HIGH.** Share links would need new format; clients may cache URLs. |
| **Breaking Change** | Yes, for share link format and stream URL handling |
| **Affected Endpoints** | `/rest/stream.view`, `/rest/getCoverArt.view`, `/rest/getShares.view`, `/share/*` |

### 6.3 Session Token Revocation
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | No mechanism to revoke active sessions or tokens |
| **Rationale** | Compromised tokens cannot be invalidated. Session management with revocation is essential for security incident response. |
| **Expected Impact** | **Security posture.** Ability to respond to credential compromise, force logout across devices. |
| **Migration Risk** | **MEDIUM.** Requires token/session storage and management endpoints. |
| **Breaking Change** | No, additive feature |
| **Affected Components** | New endpoint: `/rest/revokeToken.view` or similar |

### 6.4 Remember-Me Token Security
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Hardcoded key "subsonic", 1-year validity |
| **Rationale** | Hardcoded keys and long token validity are security risks. Configurable keys and shorter validity with refresh would improve security. |
| **Expected Impact** | **Token security.** Reduced risk from token theft, configurable security posture. |
| **Migration Risk** | **MEDIUM.** Existing tokens would be invalidated on key change. |
| **Breaking Change** | Potentially, if key is changed |
| **Affected Components** | Web UI remember-me functionality |

---

## 7. API Surface Improvements

### 7.1 RESTController Decomposition
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Single 2520-line RESTController with 30+ dependencies |
| **Rationale** | God class anti-pattern. Decomposition into focused controllers (BrowseController, PlaylistController, UserController, etc.) would improve maintainability and testability. |
| **Expected Impact** | **Maintainability.** Easier testing, clearer separation of concerns, parallel development. |
| **Migration Risk** | **MEDIUM.** Internal refactoring, no API change if URL mappings preserved. |
| **Breaking Change** | No, if URL patterns preserved |
| **Affected Components** | RESTController.java (internal) |

### 7.2 Batch Operations
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Single-item operations for star, rating, scrobble |
| **Rationale** | Bulk operations (star multiple items, rate multiple songs) reduce round trips and improve mobile performance. |
| **Expected Impact** | **Network efficiency.** Fewer API calls for bulk actions. |
| **Migration Risk** | **LOW.** Additive endpoints. |
| **Breaking Change** | No |
| **Affected Endpoints** | New batch endpoints for star, rating, scrobble |

### 7.3 Search Improvements
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Lucene-based, three separate search endpoints (deprecated search, search2, search3) |
| **Rationale** | Multiple search versions create confusion. Unified search with facets, filters, and modern full-text search would improve discoverability. |
| **Expected Impact** | **Search UX.** Better search results, filtering capabilities. |
| **Migration Risk** | **MEDIUM.** May require search index rebuild; new endpoint parameters. |
| **Breaking Change** | No, if implemented as new search endpoint |
| **Affected Endpoints** | `/rest/search.view`, `/rest/search2.view`, `/rest/search3.view` |

### 7.4 ID Format Standardization
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Mixed: numeric IDs and hex-encoded path strings; special prefixes (al-, ar-, pl-, pod-) |
| **Rationale** | Multiple ID formats create complexity. Standardized UUID or integer IDs would simplify client implementation and enable database migrations. |
| **Expected Impact** | **Simplification.** Consistent ID handling across API. |
| **Migration Risk** | **HIGH.** All clients would need updates for new ID format. |
| **Breaking Change** | Yes, changes all entity IDs in API |
| **Affected Endpoints** | All endpoints that accept or return IDs |

---

## 8. Client Compatibility

### 8.1 OpenAPI Specification
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | XSD schema only, no OpenAPI/Swagger spec |
| **Rationale** | OpenAPI specification enables automatic client generation, interactive documentation, and API testing tools. |
| **Expected Impact** | **Developer experience.** Auto-generated clients, Swagger UI, better onboarding. |
| **Migration Risk** | **LOW.** Documentation/specification addition only. |
| **Breaking Change** | No |
| **Affected Components** | New artifact: OpenAPI YAML/JSON specification |

### 8.2 Server-Sent Events for Real-Time
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | Polling required for real-time updates |
| **Rationale** | SSE is simpler than WebSocket for one-way real-time updates (now playing, chat). Better fallback compatibility than WebSocket. |
| **Expected Impact** | **Real-time updates.** Lower latency than polling, simpler than WebSocket. |
| **Migration Risk** | **LOW.** Additive feature, polyfills available for older browsers. |
| **Breaking Change** | No |
| **Affected Endpoints** | New SSE endpoints for real-time data |

### 8.3 CORS Configuration
| Attribute | Value |
|-----------|-------|
| **Tag** | `FUTURE_RELEASE_ONLY` |
| **Current State** | No explicit CORS configuration |
| **Rationale** | Web-based clients and browser extensions need proper CORS headers. Current DWR configuration disables cross-domain session security but doesn't provide proper CORS. |
| **Expected Impact** | **Web client support.** Enables browser-based client implementations. |
| **Migration Risk** | **LOW.** Additive headers. |
| **Breaking Change** | No |
| **Affected Components** | All API responses |

---

## Summary Table

| Category | Candidate Count | Avg Migration Risk | Breaking Changes |
|----------|-----------------|-------------------|------------------|
| Authentication | 3 | HIGH | 2 |
| API Versioning | 3 | MEDIUM | 1 |
| Response Format | 4 | MEDIUM | 0 |
| Error Handling | 3 | LOW-MEDIUM | 0 |
| Performance | 4 | MEDIUM | 0 |
| Security | 4 | MEDIUM-HIGH | 2 |
| API Surface | 4 | MEDIUM | 1 |
| Client Compatibility | 3 | LOW | 0 |
| **TOTAL** | **28** | - | **6** |

---

## Risk Classification

- **LOW:** Internal changes, additive features, no client updates required
- **MEDIUM:** Client cooperation beneficial, may require configuration changes
- **HIGH:** Breaking changes, client updates mandatory, data migration required

---

## Document Status

| Attribute | Value |
|-----------|-------|
| **Status** | Complete |
| **Tag Compliance** | All 28 candidates tagged `FUTURE_RELEASE_ONLY` |
| **Scope** | Deferred to potential far-future release |
| **Verification** | `grep -n "FUTURE_RELEASE_ONLY" .sisyphus/evidence/task-5-future-api-candidates.md` |
