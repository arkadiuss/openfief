---
title: The context that asked is told of every end without its change, and a failure keeps the request
status: active
sourceFile: internal/identity/app/approvalending_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decision D-244, docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T20:00:11.589Z'
id: TEST-identity-approval-ending-app
type: test
---
Over an in-memory store: a request denied, expired, superseded, withdrawn or voided, open or approved, is told of once with how it ends; when the context fails, the request stays as it was, with no audit entry, and past its expiry is neither approved nor used, and ends the next time; a change made, or a rule's refusal, is no end; 130 requests that can't end don't keep later ones from it; and a request of a kind the core doesn't serve is not begun or ended.