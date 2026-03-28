# ADR 0001: Java Reference Boundary

## Status

**Accepted**

## Context

The Subsonic codebase (Java 5.3) is being rebuilt as a modern Go-based platform. During the rebuild period, we need to clearly define the relationship between the legacy Java codebase and the new Go implementation.

The legacy Java codebase:
- Implements the Subsonic REST API (version 1.13.0)
- Uses Spring 2.5.6, Acegi Security, and other outdated frameworks
- Contains JSP-based web UI
- Includes a partially-implemented Kotlin/Spring strangler fig migration (`compat/` package)

The Go rebuild:
- Will implement the same Subsonic REST API for client compatibility
- Uses PostgreSQL, containerized services, and modern Go patterns
- Will have a new React-based web UI
- Targets full cutover (no live Java/Go coexistence)

## Decision

We designate the **Java codebase as a read-only behavioral oracle** for the duration of the Go rebuild.

### Core Principles

1. **No New Production Logic in Java**
   The Java codebase will receive no new features or production logic. All new development happens in Go.

2. **Java is the Source of Truth for Behavior**
   When implementing Go endpoints, the Java implementation (`RESTController`, `StreamController`, `RESTRequestParameterProcessingFilter`) defines the expected behavior. Discrepancies are bugs in the Go implementation, not the Java reference.

3. **Contract Validation Against Java Artifacts**
   - XML responses must validate against `subsonic-rest-api.xsd`
   - New golden fixtures are captured from Java responses
   - Parity tests compare Go output against Java fixtures

4. **Strangler Fig Artifacts are Frozen**
   The `compat/` package artifacts (`CompatibilityEdge`, `RoutingFlag`, `MusicFoldersService`, `ShadowParityRunner`) are:
   - **Not extended** with new functionality
   - **Reference-only** for understanding legacy patterns
   - **Marked for removal** before final cutover

### Consequences

#### Positive

- **Clear boundary**: Developers know where to implement new features (Go only)
- **Stable reference**: Java behavior won't drift during rebuild
- **Simpler validation**: Go output is compared against fixed Java artifacts
- **No dual-write complexity**: No need for Java/Go synchronization

#### Negative

- **Bug-for-bug compatibility**: Go may need to replicate legacy quirks
- **No incremental Java fixes**: Java bugs stay until Go replaces them
- **Fixture maintenance**: Golden fixtures must be regenerated if Java behavior changes (but it won't)

## Alternatives Considered

### 1. Live Java/Go Coexistence with Traffic Splitting

**Rejected**: The plan explicitly states "no production coexistence required." Traffic splitting adds operational complexity without benefit for a full-cutover strategy.

### 2. Extend Java Strangler Fig Pattern

**Rejected**: The existing `compat/` package demonstrates the strangler pattern but we've chosen to rebuild in Go rather than continue incrementally modernizing Java. The strangler artifacts are now reference material.

### 3. Fix Java Bugs During Rebuild

**Rejected**: Modifying Java behavior would invalidate existing golden fixtures and make parity validation ambiguous. Bug fixes happen in Go with explicit decisions about backward compatibility.

## Implementation

### Reference Sources

The following Java files are authoritative for their domains:

| Domain | Authoritative Source |
|--------|---------------------|
| REST API behavior | `RESTController.java` |
| Streaming/transcoding | `StreamController.java` |
| Authentication/version | `RESTRequestParameterProcessingFilter.java` |
| XML schema | `subsonic-rest-api.xsd` |
| Test fixtures | `contract-fixtures/rest/*.xml` |
| UI surfaces | `jsp/*.jsp` |

### Verification

The Go implementation is verified against Java by:

1. **XSD Validation**: All XML responses validate against the XSD schema
2. **Golden Fixtures**: Response matching against captured Java fixtures
3. **Shadow Testing** (optional): Runtime comparison against live Java for edge cases
4. **Contract Tests**: Port `RestGoldenFixtureTest` patterns to Go

### Artifact Dispositions

| Artifact | Disposition | Rationale |
|----------|-------------|-----------|
| `CompatibilityEdge.java` | `reference-only` | Routing layer not needed for Go rebuild |
| `RoutingFlag.java` | `remove-before-cutover` | Feature flags add no value to Go |
| `MusicFoldersService.java` | `preserve-for-fixtures` | Demonstrates expected response shape |
| `ShadowParityRunner.java.bak` | `reference-only` | Already archived; pattern useful for Go tests |

## References

- Reference Baseline: [../reference-baseline.md](../reference-baseline.md)
- Plan: `.sisyphus/plans/go-modernization-roadmap.md`
- Original Subsonic API Documentation: `subsonic-main/src/main/webapp/WEB-INF/jsp/api.jsp`

## History

- 2026-03-26: Initial ADR created as part of Task 1 (Freeze Java as Reference Baseline)
