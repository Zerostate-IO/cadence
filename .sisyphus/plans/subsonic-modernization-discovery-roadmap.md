# Subsonic Modernization Discovery and Compatibility-First Roadmap

## TL;DR
> **Summary**: Build a decision-safe understanding of the legacy Subsonic monolith, then establish compatibility gates and extraction seams so modernization can proceed without breaking existing REST/Sonos/WAP clients.
> **Deliverables**:
> - Architecture and dependency map of the current system
> - External contract inventory and golden compatibility baselines
> - CI/verification guardrails with automated compatibility checks
> - First extraction milestone (read-only capability) behind a compatibility edge
> - Future API improvement register (documented only, deferred to far-future release)
> **Effort**: XL
> **Parallel**: YES - 3 waves
> **Critical Path**: Task 1 -> Task 6 -> Task 11 -> Task 12 -> Task 13 -> Task 14 -> Task 15

## Context
### Original Request
Map this long-idle Subsonic clone to deeply understand it and prepare for modernization.

### Interview Summary
- User wants map + modernization roadmap in this first plan.
- Backward compatibility for existing API/remote clients must be strict.
- Test strategy is tests-after baseline (with mandatory agent-executed QA scenarios).
- If API/remote-client improvements are discovered, record only as far-future candidates, not current release scope.

### Metis Review (gaps addressed)
- Added explicit guardrails against big-bang upgrades and silent contract drift.
- Added compatibility-first gates (golden responses, schema checks, behavior parity).
- Added scope boundaries to prevent accidental UI rewrite/microservice sprawl in the first track.
- Added rollback and shadow-parity requirements before any routed extraction.

## Work Objectives
### Core Objective
Produce an execution-ready modernization path that preserves external behavior while creating internal modernization seams.

### Deliverables
- Verified architecture map and hotspot inventory.
- Contract inventory for REST (`/rest/*`), Sonos SOAP (`/ws/*`), WAP (`/wap/*`), and key web routes (`*.view`).
- Compatibility test harness (golden fixtures + schema/parity checks).
- CI baseline with automated gates for build, tests, and compatibility checks.
- First read-only extraction routed through a compatibility edge with rollback control.
- Deferred API enhancement register for far-future release planning.

### Definition of Done (verifiable conditions with commands)
- `test -f .sisyphus/evidence/task-2-architecture-map.md`
- `test -f .sisyphus/evidence/task-3-contract-inventory.md`
- `test -f .sisyphus/evidence/task-5-future-api-candidates.md`
- `mvn -q -pl subsonic-main test`
- `mvn -q -pl subsonic-main -Dtest="*Contract*" test`
- `git grep -n "rest/" subsonic-main/src/main/webapp/WEB-INF/web.xml`

### Must Have
- Preserve URL patterns, payload shape, auth semantics, and status behavior for existing REST/Sonos/WAP clients.
- Capture golden compatibility evidence before and after any extraction.
- Keep first extraction read-only and rollback-safe.
- Keep all discovered API/client improvements in deferred backlog only.

### Must NOT Have (guardrails, AI slop patterns, scope boundaries)
- No breaking API or client behavior changes in this modernization track.
- No removal or renaming of externally visible routes in `web.xml` mappings.
- No big-bang framework rewrite without compatibility gates.
- No UI re-platform rewrite as part of this first roadmap.
- No release of deferred API improvements from the far-future candidate list.

## Verification Strategy
> ZERO HUMAN INTERVENTION - all verification is agent-executed.
- Test decision: tests-after baseline using Maven + existing JUnit suite, then added contract/smoke tests.
- QA policy: every task includes happy-path and failure/edge scenarios with deterministic commands.
- Evidence: `.sisyphus/evidence/task-{N}-{slug}.{ext}`

## Execution Strategy
### Parallel Execution Waves
> Target: 5-8 tasks per wave. <3 per wave (except final) = under-splitting.
> Extract shared dependencies as Wave-1 tasks for max parallelism.

Wave 1: Discovery and compatibility policy foundation (Tasks 1-5)
Wave 2: Automated safety net and CI gates (Tasks 6-10)
Wave 3: Compatibility-edge extraction and modernization backlog closure (Tasks 11-15)

### Dependency Matrix (full, all tasks)
| Task | Depends On | Blocks |
|---|---|---|
| 1 | - | 6, 9, 10 |
| 2 | - | 6, 11, 15 |
| 3 | - | 6, 7, 8, 11 |
| 4 | - | 6, 11, 12 |
| 5 | 2, 3 | 15 |
| 6 | 1, 2, 3, 4 | 7, 8, 9, 10, 11 |
| 7 | 6 | 11, 13, 14 |
| 8 | 6 | 11, 14 |
| 9 | 1, 6, 7, 8 | 10, 11, 13 |
| 10 | 1, 6, 9 | 11, 15 |
| 11 | 2, 3, 4, 6, 7, 8, 9, 10 | 12, 13, 14 |
| 12 | 4, 11 | 13, 14 |
| 13 | 7, 8, 11, 12 | 14, 15 |
| 14 | 7, 8, 11, 12, 13 | 15 |
| 15 | 2, 5, 10, 14 | Final Verification |

### Agent Dispatch Summary (wave -> task count -> categories)
| Wave | Tasks | Category Mix |
|---|---:|---|
| Wave 1 | 5 | deep (2), writing (2), unspecified-high (1) |
| Wave 2 | 5 | unspecified-high (3), deep (1), quick (1) |
| Wave 3 | 5 | deep (2), unspecified-high (2), writing (1) |
| Final | 4 | oracle, unspecified-high, unspecified-high(+playwright), deep |

## TODOs
> Implementation + Test = ONE task. Never separate.
> EVERY task MUST have: Agent Profile + Parallelization + QA Scenarios.

<!-- TASK DETAILS INSERTED BELOW -->

- [x] 1. Establish reproducible baseline build/runtime snapshot

  **What to do**: Create a baseline verification script and report that captures local toolchain details, module build status, and test status without changing runtime behavior. Persist results to `.sisyphus/evidence/task-1-baseline-snapshot.md` and include command transcript links.
  **Must NOT do**: Do not upgrade dependencies, do not refactor source code, and do not treat baseline build failures as blockers if they are documented with exact root cause.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` - Reason: mixed build/toolchain diagnostics across a legacy multi-module Maven repo.
  - Skills: `[]` - Reason: standard shell + Maven analysis is sufficient.
  - Omitted: `[playwright]` - Reason: no browser interaction required.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: [6, 9, 10] | Blocked By: [-]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `pom.xml:87` - module composition and profile boundaries.
  - Pattern: `subsonic-main/pom.xml:384` - main WAR build lifecycle hooks.
  - Pattern: `subsonic-booter/pom.xml:70` - packaging profile for runnable booter artifact.
  - Test: `subsonic-main/src/test/java/net/sourceforge/subsonic/service/SettingsServiceTestCase.java` - existing test naming/execution conventions.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-1-baseline-snapshot.md`
  - [ ] `grep -n "subsonic-main" .sisyphus/evidence/task-1-baseline-snapshot.md`
  - [ ] `grep -n "mvn -q -pl subsonic-main test" .sisyphus/evidence/task-1-baseline-snapshot.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Baseline snapshot generated with complete command log
    Tool: Bash
    Steps: Run the baseline script; then verify report contains tool versions, compile/test commands, and PASS/FAIL outcomes for each command.
    Expected: Report exists, includes all executed commands and non-empty outcome section.
    Evidence: .sisyphus/evidence/task-1-baseline-snapshot.md

  Scenario: Missing-tool failure is captured deterministically
    Tool: Bash
    Steps: Execute baseline script with an intentionally invalid MAVEN command override (e.g., MAVEN_BIN=mvn-not-found) in a controlled run.
    Expected: Script exits non-zero and records exact missing tool error in failure section.
    Evidence: .sisyphus/evidence/task-1-baseline-snapshot-error.txt
  ```

  **Commit**: YES | Message: `chore(baseline): add reproducible build and runtime snapshot` | Files: [.sisyphus/evidence/task-1-baseline-snapshot.md, scripts/verification/baseline-snapshot.sh]

- [x] 2. Build architecture map and hotspot inventory

  **What to do**: Produce an evidence-backed architecture map covering module boundaries, request flow (web.xml -> servlet mapping -> controller -> service -> dao), and hotspot classes by complexity/centrality. Save as `.sisyphus/evidence/task-2-architecture-map.md`.
  **Must NOT do**: Do not infer undocumented runtime behavior; every hotspot claim must reference concrete files.

  **Recommended Agent Profile**:
  - Category: `deep` - Reason: requires code-path synthesis across configuration and code layers.
  - Skills: `[]` - Reason: repository exploration and structured writing are enough.
  - Omitted: `[frontend-ui-ux]` - Reason: this is architectural analysis, not UI redesign.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: [6, 11, 15] | Blocked By: [-]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml:49` - URL pattern to servlet/filter entry points.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/subsonic-servlet.xml:415` - handler mapping map (`*.view`, `/rest/**`, `/stream/**`, `/hls/**`, `/wap/**`).
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/applicationContext-service.xml:74` - service wiring and dependency graph.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java:154` - central REST multi-action controller.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SettingsService.java` - high-centrality state/config service.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-2-architecture-map.md`
  - [ ] `grep -n "Request Flow" .sisyphus/evidence/task-2-architecture-map.md`
  - [ ] `grep -n "RESTController" .sisyphus/evidence/task-2-architecture-map.md`
  - [ ] `grep -n "Hotspots" .sisyphus/evidence/task-2-architecture-map.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Architecture map includes full runtime path and module ownership
    Tool: Bash
    Steps: Validate markdown has sections for modules, route mappings, service layer, DAO layer, and hotspot inventory with file references.
    Expected: All mandatory sections exist and each hotspot entry references at least one concrete path.
    Evidence: .sisyphus/evidence/task-2-architecture-map.md

  Scenario: Broken reference detection catches invalid path
    Tool: Bash
    Steps: Run a reference validator script against map file after inserting one invalid path in a test copy.
    Expected: Validator returns non-zero and flags invalid reference line.
    Evidence: .sisyphus/evidence/task-2-architecture-map-error.txt
  ```

  **Commit**: YES | Message: `docs(architecture): add system map and hotspot inventory` | Files: [.sisyphus/evidence/task-2-architecture-map.md, scripts/verification/validate-doc-references.sh]

- [x] 3. Generate strict external contract inventory (REST/Sonos/WAP/Web routes)

  **What to do**: Build a contract inventory that enumerates externally visible surfaces, request parameters, response formats, and compatibility constraints. Include REST version assumptions, SOAP/WSDL surfaces, WAP endpoints, and web route mappings. Save as `.sisyphus/evidence/task-3-contract-inventory.md`.
  **Must NOT do**: Do not propose or apply contract changes in this task; inventory only.

  **Recommended Agent Profile**:
  - Category: `deep` - Reason: requires protocol-level synthesis across XML schema, controllers, and servlet mappings.
  - Skills: `[]` - Reason: static analysis and documentation only.
  - Omitted: `[playwright]` - Reason: no UI automation needed to inventory contract.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: [6, 7, 8, 11] | Blocked By: [-]

  **References** (executor has NO interview context — be exhaustive):
  - API/Type: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd:7` - protocol schema version and response model.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java:204` - representative REST actions (`ping`, `getMusicFolders`, `getIndexes`).
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:82` - credential/client/version parameter rules (`u`, `p`, `s`, `t`, `v`, `c`).
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml:69` - `/rest/*`, `/ws/*`, `/wap`, `*.view` exposure.
  - External: `subsonic-sonos-api/src/main/resources/sonos-1.1.wsdl` - Sonos SOAP contract source.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-3-contract-inventory.md`
  - [ ] `grep -n "REST" .sisyphus/evidence/task-3-contract-inventory.md`
  - [ ] `grep -n "Sonos SOAP" .sisyphus/evidence/task-3-contract-inventory.md`
  - [ ] `grep -n "WAP" .sisyphus/evidence/task-3-contract-inventory.md`
  - [ ] `grep -n "Compatibility Constraints" .sisyphus/evidence/task-3-contract-inventory.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Contract inventory captures all externally routed surfaces
    Tool: Bash
    Steps: Compare documented route list against route patterns from web.xml and subsonic-servlet.xml.
    Expected: No missing route families among REST, Sonos SOAP, WAP, and view routes.
    Evidence: .sisyphus/evidence/task-3-contract-inventory.md

  Scenario: Missing route family check fails when one family removed
    Tool: Bash
    Steps: Run coverage validator against a modified test copy with Sonos section removed.
    Expected: Validator exits non-zero and reports missing Sonos contract section.
    Evidence: .sisyphus/evidence/task-3-contract-inventory-error.txt
  ```

  **Commit**: YES | Message: `docs(contract): catalog external compatibility surfaces` | Files: [.sisyphus/evidence/task-3-contract-inventory.md, scripts/verification/validate-contract-coverage.sh]

- [x] 4. Lock authentication/session invariants for compatibility perimeter

  **What to do**: Document non-negotiable auth/session behavior for REST, web, Sonos, and WAP paths, including parameter auth (`u/p`, `s/t`), API version checks (`v`), client requirement (`c`), role constraints, and anonymous route rules. Save as `.sisyphus/evidence/task-4-auth-invariants.md`.
  **Must NOT do**: Do not alter auth implementation in this task and do not normalize behavior differences away; document actual behavior as-is.

  **Recommended Agent Profile**:
  - Category: `writing` - Reason: behavior specification requires precision and explicit policy language.
  - Skills: `[]` - Reason: static source and config inspection is sufficient.
  - Omitted: `[playwright]` - Reason: no browser automation needed for invariant capture.

  **Parallelization**: Can Parallel: YES | Wave 1 | Blocks: [6, 11, 12] | Blocked By: [-]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/applicationContext-security.xml:13` - route-specific Acegi filter chain.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/applicationContext-security.xml:98` - route authorization mapping and roles.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:82` - request parameter extraction and validation order.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:123` - API version mismatch semantics.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/domain/User.java` - role model used by authorization.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-4-auth-invariants.md`
  - [ ] `grep -n "u/p" .sisyphus/evidence/task-4-auth-invariants.md`
  - [ ] `grep -n "s/t" .sisyphus/evidence/task-4-auth-invariants.md`
  - [ ] `grep -n "Role Constraints" .sisyphus/evidence/task-4-auth-invariants.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Auth invariant document covers all auth modes and route classes
    Tool: Bash
    Steps: Run markdown structure validator to verify sections for REST parameter auth, basic auth/session reuse, route anonymity, and role gates.
    Expected: All required sections exist with at least one concrete source reference each.
    Evidence: .sisyphus/evidence/task-4-auth-invariants.md

  Scenario: Missing auth mode detection fails deterministically
    Tool: Bash
    Steps: Validate a test copy with token-auth (`s/t`) section removed.
    Expected: Validator exits non-zero and reports missing token-auth invariant block.
    Evidence: .sisyphus/evidence/task-4-auth-invariants-error.txt
  ```

  **Commit**: YES | Message: `docs(auth): define strict compatibility invariants` | Files: [.sisyphus/evidence/task-4-auth-invariants.md, scripts/verification/validate-auth-invariants.sh]

- [x] 5. Create far-future API and remote-client improvement register

  **What to do**: Create a deferred improvements register listing possible API/client enhancements discovered during mapping, each tagged `FUTURE_RELEASE_ONLY` with rationale, expected impact, and migration risk. Save to `.sisyphus/evidence/task-5-future-api-candidates.md`.
  **Must NOT do**: Do not include any candidate as in-scope for the current modernization track; all entries must be explicitly deferred.

  **Recommended Agent Profile**:
  - Category: `writing` - Reason: requires clear scope partitioning and product-facing language.
  - Skills: `[]` - Reason: synthesis from completed discovery artifacts.
  - Omitted: `[deep]` - Reason: technical deep-dive already captured in earlier tasks.

  **Parallelization**: Can Parallel: NO | Wave 1 | Blocks: [15] | Blocked By: [2, 3]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `.sisyphus/evidence/task-2-architecture-map.md` - hotspot and complexity findings.
  - Pattern: `.sisyphus/evidence/task-3-contract-inventory.md` - current external contract surface.
  - API/Type: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` - current REST schema boundary.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` - current endpoint implementation shape.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-5-future-api-candidates.md`
  - [ ] `grep -n "FUTURE_RELEASE_ONLY" .sisyphus/evidence/task-5-future-api-candidates.md`
  - [ ] `grep -n "Out of Scope for Current Track" .sisyphus/evidence/task-5-future-api-candidates.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Deferred register enforces explicit out-of-scope tagging
    Tool: Bash
    Steps: Run checker that every candidate row contains FUTURE_RELEASE_ONLY and a migration-risk note.
    Expected: All entries pass policy check with no untagged candidate.
    Evidence: .sisyphus/evidence/task-5-future-api-candidates.md

  Scenario: Untagged improvement candidate fails policy check
    Tool: Bash
    Steps: Run checker on a test copy with one candidate missing FUTURE_RELEASE_ONLY marker.
    Expected: Checker exits non-zero and reports violating row.
    Evidence: .sisyphus/evidence/task-5-future-api-candidates-error.txt
  ```

  **Commit**: YES | Message: `docs(scope): record deferred api improvement candidates` | Files: [.sisyphus/evidence/task-5-future-api-candidates.md, scripts/verification/check-future-only-policy.sh]

- [x] 6. Build compatibility harness skeleton (contract test framework)

  **What to do**: Add a compatibility test harness in `subsonic-main` that can execute golden request/response tests, schema checks, and route availability checks. Provide base fixtures and helper utilities for REST XML normalization and response comparison.
  **Must NOT do**: Do not change business logic endpoints in this task; harness introduction only.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` - Reason: introduces reusable test infrastructure in a legacy Maven module.
  - Skills: `[]` - Reason: no special external library expertise required beyond existing stack.
  - Omitted: `[quick]` - Reason: scope exceeds trivial single-file changes.

  **Parallelization**: Can Parallel: NO | Wave 2 | Blocks: [7, 8, 9, 10, 11] | Blocked By: [1, 2, 3, 4]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `subsonic-main/pom.xml` - test dependency baseline and plugin setup.
  - Test: `subsonic-main/src/test/java/net/sourceforge/subsonic/dao/DaoTestCaseBase.java` - existing test fixture style.
  - API/Type: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` - XML response schema target.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/JAXBWriter.java` - response serialization conventions.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -d subsonic-main/src/test/java/net/sourceforge/subsonic/contract`
  - [ ] `test -d subsonic-main/src/test/resources/contract-fixtures`
  - [ ] `mvn -q -pl subsonic-main -Dtest="*ContractHarness*" test`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Harness compiles and executes baseline contract harness tests
    Tool: Bash
    Steps: Run Maven targeted test command for harness package and verify successful completion.
    Expected: Exit code 0 and non-empty test report under surefire-reports.
    Evidence: .sisyphus/evidence/task-6-contract-harness.txt

  Scenario: Invalid fixture format is rejected
    Tool: Bash
    Steps: Execute harness with an intentionally malformed XML fixture.
    Expected: Test fails with explicit fixture parse/validation error message.
    Evidence: .sisyphus/evidence/task-6-contract-harness-error.txt
  ```

  **Commit**: YES | Message: `test(contract): add compatibility harness foundation` | Files: [subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*, subsonic-main/src/test/resources/contract-fixtures/*, .sisyphus/evidence/task-6-contract-harness.txt]

- [x] 7. Capture and codify REST golden fixtures

  **What to do**: Capture representative golden REST responses for a fixed dataset and codify them as versioned fixtures (including success and error responses). Cover `ping`, `getMusicFolders`, `getIndexes`, and one auth-failure case.
  **Must NOT do**: Do not broaden endpoint scope to full API in this first pass; keep fixture set focused and stable.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` - Reason: deterministic fixture generation in legacy environment with controlled inputs.
  - Skills: `[]` - Reason: shell + test utilities are sufficient.
  - Omitted: `[playwright]` - Reason: endpoint-level HTTP testing only.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: [9, 11, 13, 14] | Blocked By: [6]

  **References** (executor has NO interview context — be exhaustive):
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java:204` - selected baseline endpoints.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java` - required query parameters and errors.
  - API/Type: `subsonic-rest-api/src/main/resources/subsonic-rest-api.xsd` - schema validation target for response XML.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -d subsonic-main/src/test/resources/contract-fixtures/rest`
  - [ ] `ls subsonic-main/src/test/resources/contract-fixtures/rest | grep -E "ping|getMusicFolders|getIndexes"`
  - [ ] `mvn -q -pl subsonic-main -Dtest="*RestGolden*" test`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: REST fixtures replay with stable normalized output
    Tool: Bash
    Steps: Run golden replay tests that normalize timestamp/order-sensitive nodes then compare to expected fixtures.
    Expected: Replay passes for all selected endpoints and auth-failure fixture.
    Evidence: .sisyphus/evidence/task-7-rest-golden.txt

  Scenario: Drifted response fixture mismatch is detected
    Tool: Bash
    Steps: Modify one expected fixture token and rerun targeted replay test.
    Expected: Test fails with diff output pinpointing mismatched node/attribute.
    Evidence: .sisyphus/evidence/task-7-rest-golden-error.txt
  ```

  **Commit**: YES | Message: `test(contract): add rest golden fixtures and replay tests` | Files: [subsonic-main/src/test/resources/contract-fixtures/rest/*, subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*RestGolden*.java, .sisyphus/evidence/task-7-rest-golden.txt]

- [x] 8. Capture Sonos SOAP and WAP golden fixtures

  **What to do**: Add golden fixture coverage for one Sonos SOAP call path and one WAP page path to guard protocol/render compatibility in modernization. Include canonicalization rules for XML differences and HTML normalization for WAP output.
  **Must NOT do**: Do not modernize Sonos/WAP behavior; this task only captures baseline contract behavior.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` - Reason: multi-protocol fixture curation and normalization.
  - Skills: `[]` - Reason: protocol fixtures can be managed with test utilities.
  - Omitted: `[frontend-ui-ux]` - Reason: validating output parity, not redesigning WAP UI.

  **Parallelization**: Can Parallel: YES | Wave 2 | Blocks: [9, 11, 14] | Blocked By: [6]

  **References** (executor has NO interview context — be exhaustive):
  - External: `subsonic-sonos-api/src/main/resources/sonos-1.1.wsdl` - SOAP contract schema.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml:85` - Sonos SOAP route mapping (`/ws/*`).
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml:57` - WAP route mapping (`/wap`).
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/jsp/wap/index.jsp` - representative WAP output template.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -d subsonic-main/src/test/resources/contract-fixtures/sonos`
  - [ ] `test -d subsonic-main/src/test/resources/contract-fixtures/wap`
  - [ ] `mvn -q -pl subsonic-main -Dtest="*SonosGolden*|*WapGolden*" test`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Sonos/WAP fixture replay passes with protocol-specific normalization
    Tool: Bash
    Steps: Run targeted Sonos and WAP replay tests using canonicalization helpers.
    Expected: Both suites pass and produce deterministic comparison output.
    Evidence: .sisyphus/evidence/task-8-sonos-wap-golden.txt

  Scenario: Missing SOAP namespace handling fails clearly
    Tool: Bash
    Steps: Strip required namespace from one Sonos fixture and rerun test.
    Expected: Test fails with namespace mismatch diagnostics.
    Evidence: .sisyphus/evidence/task-8-sonos-wap-golden-error.txt
  ```

  **Commit**: YES | Message: `test(contract): add sonos and wap golden fixtures` | Files: [subsonic-main/src/test/resources/contract-fixtures/sonos/*, subsonic-main/src/test/resources/contract-fixtures/wap/*, subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*SonosGolden*.java, subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*WapGolden*.java]

- [x] 9. Add strict auth/version/error contract tests

  **What to do**: Implement contract tests for auth and protocol error semantics defined by `RESTRequestParameterProcessingFilter`: missing parameter, not authenticated, protocol mismatch (client too old/server too old), and licensed/not licensed paths.
  **Must NOT do**: Do not change error code definitions or error message mapping in production code while adding these tests.

  **Recommended Agent Profile**:
  - Category: `deep` - Reason: nuanced behavior checks across auth filters and response writer.
  - Skills: `[]` - Reason: direct test coding against existing semantics.
  - Omitted: `[quick]` - Reason: behavior matrix is non-trivial.

  **Parallelization**: Can Parallel: NO | Wave 2 | Blocks: [10, 11, 13] | Blocked By: [1, 6, 7, 8]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:96` - missing-parameter and version/client checks.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:123` - version mismatch logic.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:137` - auth branch behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/security/RESTRequestParameterProcessingFilter.java:171` - license gate behavior.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` - error code enum used in responses.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `mvn -q -pl subsonic-main -Dtest="*AuthContract*|*VersionContract*" test`
  - [ ] `test -f .sisyphus/evidence/task-9-auth-version-contract.txt`
  - [ ] `grep -n "MISSING_PARAMETER" .sisyphus/evidence/task-9-auth-version-contract.txt`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: All expected auth/version error contracts pass
    Tool: Bash
    Steps: Run targeted contract tests for auth and version semantics against baseline fixture matrix.
    Expected: Tests pass and log includes expected error code names.
    Evidence: .sisyphus/evidence/task-9-auth-version-contract.txt

  Scenario: Intentional mismatch between expected and actual error code fails test
    Tool: Bash
    Steps: Alter one expected fixture from NOT_AUTHENTICATED to MISSING_PARAMETER and rerun targeted test.
    Expected: Test fails with explicit code mismatch details.
    Evidence: .sisyphus/evidence/task-9-auth-version-contract-error.txt
  ```

  **Commit**: YES | Message: `test(contract): enforce auth and version error semantics` | Files: [subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*AuthContract*.java, subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*VersionContract*.java, .sisyphus/evidence/task-9-auth-version-contract.txt]

- [x] 10. Add CI compatibility gate workflow

  **What to do**: Add a CI workflow that runs module build, baseline tests, and contract test suites with artifact upload of evidence logs. Configure it to fail on contract regressions.
  **Must NOT do**: Do not add deployment/publish steps or environment mutation beyond test execution.

  **Recommended Agent Profile**:
  - Category: `quick` - Reason: focused workflow definition once test commands are established.
  - Skills: `[]` - Reason: standard CI YAML authoring.
  - Omitted: `[deep]` - Reason: architecture decisions already made by preceding tasks.

  **Parallelization**: Can Parallel: NO | Wave 2 | Blocks: [11, 15] | Blocked By: [1, 6, 9]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `pom.xml` - module and profile topology.
  - Pattern: `subsonic-main/pom.xml` - target module for contract tests.
  - Test: `.sisyphus/evidence/task-6-contract-harness.txt` - validated test command set.
  - Test: `.sisyphus/evidence/task-9-auth-version-contract.txt` - contract pass criteria.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .github/workflows/compatibility-gate.yml`
  - [ ] `grep -n "mvn -q -pl subsonic-main test" .github/workflows/compatibility-gate.yml`
  - [ ] `grep -n "Dtest=.*Contract" .github/workflows/compatibility-gate.yml`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: CI workflow validates YAML and includes contract gate steps
    Tool: Bash
    Steps: Run local workflow lint/parse check and grep for required Maven contract test invocations.
    Expected: Workflow parses successfully and required steps are present.
    Evidence: .sisyphus/evidence/task-10-ci-gate.txt

  Scenario: Contract gate failure path is enforced
    Tool: Bash
    Steps: Simulate a failing contract test command in local dry-run script mirroring CI order.
    Expected: Script exits non-zero and marks pipeline stage as failed.
    Evidence: .sisyphus/evidence/task-10-ci-gate-error.txt
  ```

  **Commit**: YES | Message: `ci(compat): add contract regression gate workflow` | Files: [.github/workflows/compatibility-gate.yml, .sisyphus/evidence/task-10-ci-gate.txt]

- [x] 11. Introduce compatibility edge with pass-through routing

  **What to do**: Implement an internal compatibility edge layer that preserves current external routes while allowing selected endpoints to be routed to legacy handlers or extracted handlers via feature flags. Start in pure pass-through mode for all routes.
  **Must NOT do**: Do not alter external route shapes, parameter names, or response schema in this task.

  **Recommended Agent Profile**:
  - Category: `deep` - Reason: high-risk routing control must preserve contract and rollback safety.
  - Skills: `[]` - Reason: implementation is internal architecture work.
  - Omitted: `[quick]` - Reason: changes touch route dispatch and compatibility behavior.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: [12, 13, 14] | Blocked By: [2, 3, 4, 6, 7, 8, 9, 10]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/web.xml` - external servlet URL surface to preserve.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/subsonic-servlet.xml:415` - existing route -> controller mapping table.
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java` - legacy route handler behavior.
  - Pattern: `.sisyphus/evidence/task-3-contract-inventory.md` - canonical external contract list.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `mvn -q -pl subsonic-main test`
  - [ ] `mvn -q -pl subsonic-main -Dtest="*Contract*" test`
  - [ ] `test -f .sisyphus/evidence/task-11-compat-edge-pass-through.txt`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Pass-through mode preserves baseline contract behavior
    Tool: Bash
    Steps: Run contract suite before and after compatibility edge introduction with all routes set to legacy.
    Expected: No contract diff and all tests remain green.
    Evidence: .sisyphus/evidence/task-11-compat-edge-pass-through.txt

  Scenario: Invalid route flag configuration fails fast
    Tool: Bash
    Steps: Start test runtime with unknown compatibility route target value.
    Expected: Runtime/test init fails with explicit configuration error.
    Evidence: .sisyphus/evidence/task-11-compat-edge-pass-through-error.txt
  ```

  **Commit**: YES | Message: `feat(compat): add pass-through compatibility edge routing` | Files: [subsonic-main/src/main/java/net/sourceforge/subsonic/compat/*, subsonic-main/src/main/webapp/WEB-INF/subsonic-servlet.xml, .sisyphus/evidence/task-11-compat-edge-pass-through.txt]

- [x] 12. Extract first read-only endpoint path (`getMusicFolders`) behind edge

  **What to do**: Extract `getMusicFolders` logic from `RESTController` into a dedicated read-only application service/facade and wire compatibility edge so this endpoint can target the new path while preserving response shape.
  **Must NOT do**: Do not extract write endpoints or streaming/transcoding paths in this milestone.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` - Reason: controlled code extraction with strict parity constraints.
  - Skills: `[]` - Reason: in-repo pattern following is primary need.
  - Omitted: `[frontend-ui-ux]` - Reason: backend API extraction only.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: [13, 14] | Blocked By: [4, 11]

  **References** (executor has NO interview context — be exhaustive):
  - API/Type: `subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java:227` - legacy `getMusicFolders` behavior.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SettingsService.java` - source of per-user music folder data.
  - Pattern: `subsonic-main/src/main/java/net/sourceforge/subsonic/service/SecurityService.java` - current-user resolution behavior.
  - Test: `subsonic-main/src/test/resources/contract-fixtures/rest/*getMusicFolders*` - golden parity baseline.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `mvn -q -pl subsonic-main -Dtest="*MusicFolders*|*Contract*" test`
  - [ ] `test -f .sisyphus/evidence/task-12-readonly-extraction.txt`
  - [ ] `grep -n "getMusicFolders" .sisyphus/evidence/task-12-readonly-extraction.txt`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Extracted getMusicFolders path matches golden response
    Tool: Bash
    Steps: Route only getMusicFolders to extracted path in test mode; run targeted contract replay.
    Expected: Response parity passes for selected fixtures.
    Evidence: .sisyphus/evidence/task-12-readonly-extraction.txt

  Scenario: Extracted path auth regression is detected
    Tool: Bash
    Steps: Run fixture with missing client parameter (`c`) against extracted route.
    Expected: Endpoint returns same error code semantics as legacy path and test fails if mismatch occurs.
    Evidence: .sisyphus/evidence/task-12-readonly-extraction-error.txt
  ```

  **Commit**: YES | Message: `refactor(rest): extract getMusicFolders behind compatibility edge` | Files: [subsonic-main/src/main/java/net/sourceforge/subsonic/compat/*, subsonic-main/src/main/java/net/sourceforge/subsonic/controller/RESTController.java, subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*MusicFolders*.java]

- [x] 13. Add shadow parity runner for legacy vs extracted route

  **What to do**: Implement a shadow-runner that executes legacy and extracted route handlers for the same request set and emits structured parity diffs (status, schema, normalized payload). Keep decision policy: extracted route cannot be promoted unless parity is clean.
  **Must NOT do**: Do not enable extracted path as default in this task.

  **Recommended Agent Profile**:
  - Category: `unspecified-high` - Reason: parity diff tooling requires robust normalization and diagnostics.
  - Skills: `[]` - Reason: local test tooling and comparison logic only.
  - Omitted: `[quick]` - Reason: multi-component validation logic.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: [14, 15] | Blocked By: [7, 8, 11, 12]

  **References** (executor has NO interview context — be exhaustive):
  - Test: `subsonic-main/src/test/resources/contract-fixtures/rest/*` - baseline REST requests/responses.
  - Test: `subsonic-main/src/test/resources/contract-fixtures/sonos/*` - Sonos parity fixtures.
  - Test: `subsonic-main/src/test/resources/contract-fixtures/wap/*` - WAP parity fixtures.
  - Pattern: `.sisyphus/evidence/task-11-compat-edge-pass-through.txt` - prior pass-through baseline.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `mvn -q -pl subsonic-main -Dtest="*ShadowParity*" test`
  - [ ] `test -f .sisyphus/evidence/task-13-shadow-parity.json`
  - [ ] `grep -n '"parityStatus"' .sisyphus/evidence/task-13-shadow-parity.json`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Shadow parity report generated for all configured fixture groups
    Tool: Bash
    Steps: Run parity suite over REST, Sonos, and WAP fixture sets.
    Expected: Report contains per-fixture parity results and aggregate pass/fail summary.
    Evidence: .sisyphus/evidence/task-13-shadow-parity.json

  Scenario: Payload drift is detected and reported with field-level diff
    Tool: Bash
    Steps: Introduce deliberate response attribute change in extracted test route and rerun parity.
    Expected: Parity suite fails and report includes exact field diff location.
    Evidence: .sisyphus/evidence/task-13-shadow-parity-error.json
  ```

  **Commit**: YES | Message: `test(parity): add legacy-vs-extracted shadow comparison runner` | Files: [subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*ShadowParity*.java, .sisyphus/evidence/task-13-shadow-parity.json]

- [x] 14. Enable selective routing switch and rollback controls

  **What to do**: Add explicit feature-flag routing controls (legacy/extracted) for selected endpoint(s), plus documented one-step rollback procedure and automated rollback verification test.
  **Must NOT do**: Do not flip default routing to extracted in production profile during this task.

  **Recommended Agent Profile**:
  - Category: `deep` - Reason: release-safety and rollback mechanics are high-risk decision points.
  - Skills: `[]` - Reason: implementation relies on internal runtime configuration.
  - Omitted: `[playwright]` - Reason: endpoint routing and config behavior only.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: [15] | Blocked By: [7, 8, 11, 12, 13]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/applicationContext-service.xml` - existing config-driven service wiring style.
  - Pattern: `subsonic-main/src/main/webapp/WEB-INF/subsonic-servlet.xml` - route wiring strategy.
  - Test: `.sisyphus/evidence/task-13-shadow-parity.json` - promotion gate input.
  - Pattern: `.sisyphus/evidence/task-4-auth-invariants.md` - auth behavior must remain unchanged.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-14-routing-rollback.md`
  - [ ] `mvn -q -pl subsonic-main -Dtest="*RoutingFlag*|*Rollback*" test`
  - [ ] `grep -n "Rollback Procedure" .sisyphus/evidence/task-14-routing-rollback.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Route switch toggles selected endpoint without contract regression
    Tool: Bash
    Steps: Run contract suite with routing flag set to legacy, then extracted, for getMusicFolders.
    Expected: Both runs pass contract checks; routing target is reflected in diagnostic logs.
    Evidence: .sisyphus/evidence/task-14-routing-rollback.md

  Scenario: Rollback procedure restores legacy path immediately
    Tool: Bash
    Steps: Enable extracted route, inject failing extracted behavior in test mode, execute rollback command.
    Expected: Legacy route restored and contract tests return to green in same run.
    Evidence: .sisyphus/evidence/task-14-routing-rollback-error.txt
  ```

  **Commit**: YES | Message: `feat(compat): add selective route flags and rollback controls` | Files: [subsonic-main/src/main/java/net/sourceforge/subsonic/compat/*, subsonic-main/src/test/java/net/sourceforge/subsonic/contract/*Rollback*.java, .sisyphus/evidence/task-14-routing-rollback.md]

- [x] 15. Publish modernization execution backlog and milestone gates

  **What to do**: Produce a prioritized modernization backlog with explicit milestone gates, dependencies, risk levels, and exit criteria for each phase after milestone 1. Include a separate "Future API Improvements" appendix sourced from Task 5 and marked non-actionable for current release.
  **Must NOT do**: Do not add unvalidated assumptions or include any deferred API candidate as immediate scope.

  **Recommended Agent Profile**:
  - Category: `writing` - Reason: final decision-complete execution plan artifact.
  - Skills: `[]` - Reason: synthesis of completed technical evidence.
  - Omitted: `[oracle]` - Reason: oracle guidance already incorporated earlier.

  **Parallelization**: Can Parallel: NO | Wave 3 | Blocks: [Final Verification] | Blocked By: [2, 5, 10, 14]

  **References** (executor has NO interview context — be exhaustive):
  - Pattern: `.sisyphus/evidence/task-2-architecture-map.md` - system hotspots and module boundaries.
  - Pattern: `.sisyphus/evidence/task-3-contract-inventory.md` - compatibility scope.
  - Pattern: `.sisyphus/evidence/task-5-future-api-candidates.md` - deferred improvement appendix.
  - Pattern: `.sisyphus/evidence/task-10-ci-gate.txt` - automation gate baseline.
  - Pattern: `.sisyphus/evidence/task-14-routing-rollback.md` - release safety and rollback readiness.

  **Acceptance Criteria** (agent-executable only):
  - [ ] `test -f .sisyphus/evidence/task-15-modernization-backlog.md`
  - [ ] `grep -n "Milestone Gates" .sisyphus/evidence/task-15-modernization-backlog.md`
  - [ ] `grep -n "Future API Improvements (Deferred)" .sisyphus/evidence/task-15-modernization-backlog.md`
  - [ ] `grep -n "FUTURE_RELEASE_ONLY" .sisyphus/evidence/task-15-modernization-backlog.md`

  **QA Scenarios** (MANDATORY — task incomplete without these):
  ```text
  Scenario: Backlog artifact is decision-complete and dependency-consistent
    Tool: Bash
    Steps: Run consistency checker over milestone dependencies, exit criteria, and gate ownership fields.
    Expected: No unresolved dependencies and every milestone has binary gate conditions.
    Evidence: .sisyphus/evidence/task-15-modernization-backlog.md

  Scenario: Deferred candidate incorrectly included in current release scope is flagged
    Tool: Bash
    Steps: Run scope policy checker on a test copy where one FUTURE_RELEASE_ONLY item is moved into near-term milestones.
    Expected: Checker exits non-zero and reports scope policy violation.
    Evidence: .sisyphus/evidence/task-15-modernization-backlog-error.txt
  ```

  **Commit**: YES | Message: `docs(plan): publish phased modernization backlog and gates` | Files: [.sisyphus/evidence/task-15-modernization-backlog.md]

## Final Verification Wave (4 parallel agents, ALL must APPROVE)
- [x] F1. Plan Compliance Audit - oracle (CONDITIONAL - Maven exec blocked by Java 25)
- [x] F2. Code Quality Review - unspecified-high (FIXED: duplicate method removed)
- [x] F3. Real Manual QA - unspecified-high (CONDITIONAL PASS - CI pattern gap)
- [x] F4. Scope Fidelity Check - deep (PASS)
- [ ] F1. Plan Compliance Audit - oracle
- [ ] F2. Code Quality Review - unspecified-high
- [ ] F3. Real Manual QA - unspecified-high (+ playwright if UI)
- [ ] F4. Scope Fidelity Check - deep

## Commit Strategy
- Use atomic commits per task where code/config artifacts are introduced.
- Keep discovery-only docs/evidence commits separate from behavior-affecting commits.
- Do not bundle compatibility edge and extraction logic in the same commit.

## Success Criteria
- External behavior parity maintained for selected REST/Sonos/WAP surfaces in all compatibility checks.
- CI gates execute automatically and block regressions.
- First routed extraction is reversible within one deployment step.
- Modernization backlog is prioritized, evidence-backed, and explicitly separates current vs far-future API changes.
