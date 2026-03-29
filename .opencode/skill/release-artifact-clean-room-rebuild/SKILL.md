---
name: release-artifact-clean-room-rebuild
description: |
  Use when a release/readiness task gets repeatedly contaminated by unrelated workspace changes,
  especially after multiple failed retries where implementation files, plan/state files, and
  release artifacts become mixed together. Solves recovery by isolating non-release changes,
  rebuilding only the minimal release artifact set, and validating the gate honestly.
---

# Release Artifact Clean-Room Rebuild

## Problem

A release or cutover task keeps failing because the workspace is contaminated by unrelated feature work.
Repeated “repair” attempts just mix more files together and make verification less trustworthy.

## Context / Trigger Conditions

- Release/readiness task has failed 2+ times
- Workspace contains a mix of product-code changes and release files
- Plan/state files or meta artifacts are being touched by execution
- Reviewer finds that release evidence does not match the actual validated scope
- You need a trustworthy release artifact set without redoing the whole product

## Solution

1. **Freeze scope** to the minimal release artifact set before any new implementation.
2. **Isolate non-release work** from the workspace so release files can be rebuilt cleanly.
3. **Rebuild only the release artifact set** instead of continuing surgical partial repairs.
4. **Validate the gate honestly**:
   - shell syntax
   - YAML/config parsing
   - quick-mode checks that do not depend on unavailable services
   - evidence files must reflect what was actually run
5. **Reject soft-pass behavior** in CI workflows (`continue-on-error`, `|| echo` gate suppression).
6. **Treat evidence path consistency as part of the artifact contract**; duplicate or stale evidence files are scope defects.

## Verification

- Minimal release artifact set is the only new output surface
- Validation commands pass for those artifacts
- Evidence file content matches the actual checks executed
- Reviewers can inspect release artifacts without unrelated feature spillover

## Example

For `go-modernization-roadmap` Task 16, the safe artifact set was:

- `.github/workflows/go-ci.yml`
- `subsonic-go/config/production.example.yaml`
- `subsonic-go/docs/release/*`
- `subsonic-go/scripts/regression-gate.sh`
- `.sisyphus/evidence/task-16-release-regression.txt`

Everything else had to be kept out of the clean-room release pass.

## Notes

- If a clean-room rebuild still fails after strict scope isolation, then escalate to a broader architecture or task-boundary rewrite.
- Do not fabricate runtime success in evidence files when only static/quick validation was run.
- A clean-room release pass is about **trustworthy artifact recovery**, not about proving every feature works end-to-end.
