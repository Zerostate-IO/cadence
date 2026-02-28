# Decisions

## 2026-02-28T21:47:43Z - Modernization Strategy
- **Approach**: Strangler-first with compatibility edge
- **Compatibility**: Strict backward compatibility for REST/Sonos/WAP clients
- **Test Strategy**: Tests-after baseline with mandatory agent-executed QA
- **API Changes**: All improvements deferred to FUTURE_RELEASE_ONLY register

## Key Guardrails
- No breaking API or client behavior changes
- No removal/renaming of externally visible routes in web.xml
- No big-bang framework rewrite without compatibility gates
- No UI re-platform rewrite in this first roadmap
- No release of deferred API improvements from far-future candidate list

## 2026-02-28 - F4 Scope Fidelity Verdict
- **Verdict**: PASS
- **Decision basis**: All five plan constraints validated against working tree and target artifacts (`web.xml`, `subsonic-servlet.xml`, `pom.xml`, JSP change set, and deferred-candidates register).
- **Compatibility stance**: Keep compatibility edge internal-only and default LEGACY until parity gates promote specific extracted endpoints.
