---
title: The context that asked takes the owner's approval, refuses it by a rule or leaves the request open
status: active
sourceFile: internal/identity/app/approvaltaking_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Proposals P-85 and P-86, docs/proposals/control-plane.md (commit 40fc4243, not decided), with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:18:40.847Z'
id: TEST-identity-approval-taking-app
type: test
---
Over an in-memory store and a software authenticator: an approval taken is used in one step; one not taken, or whose taker fails, leaves the request open with what the taker wrote rolled back, its signature refused in its own ceremony and in a new one, and a new signature accepted; a rule's refusal ends the request and keeps what the taker wrote; a taker that says one thing and does another changes nothing; and a kill ends what is pending for its subjects, open or approved, and nothing else.