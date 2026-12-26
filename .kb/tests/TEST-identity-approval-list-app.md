---
title: The owner lists and takes back approvals, and a kind's pending requests are bounded
status: active
sourceFile: internal/identity/app/approvallist_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:29.415Z'
id: TEST-identity-approval-list-app
type: test
---
Over an in-memory store: pages give every pending approval once in the order of expiry; a kind over its bound is refused with nothing changed, its own or the default, but not a request that takes another's place; the owner withdraws an approved, unused approval and nothing else, one by one, or with every open request as they sign out everywhere; and an approval of a kind no longer served makes no change.