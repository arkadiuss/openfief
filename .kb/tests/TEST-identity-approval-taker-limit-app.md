---
title: An approval whose taker doesn't return in its time isn't taken
status: active
sourceFile: internal/identity/app/approvaltakerlimit_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T23:41:42.873Z'
id: TEST-identity-approval-taker-limit-app
type: test
---
Over an in-memory store: a taker that approved and then panics, waits too long or returns late leaves the request open with no signature and its ceremony spent, and the owner approves again; one that never returns ends the owner's wait and isn't asked again until it returned; and one that returned in time is waited for, however slow the commit.