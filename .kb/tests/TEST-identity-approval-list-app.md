---
title: The owner lists and takes back approvals, and a kind's pending requests are bounded
status: active
sourceFile: internal/identity/app/approvallist_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:29:49.512Z'
id: TEST-identity-approval-list-app
type: test
---
Over an in-memory store: pages give every pending approval once in the order of expiry; a kind over its bound is refused with nothing changed, its own or the default, but not a request that takes another's place; the owner withdraws an approved, unused approval and nothing else, one by one or as they sign out everywhere, all or nothing with what the context lets go of; and an approval of a kind no longer served makes no change.