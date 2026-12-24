---
title: The context that asked is told of every end without its change, once
status: active
sourceFile: internal/identity/app/approvalending_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:27.254Z'
id: TEST-identity-approval-ending-app
type: test
---
Over an in-memory store: a request denied, expired, superseded, withdrawn or voided, by the owner, the clock or the context, open or approved, is told of once with how it ends; when the context fails, what it ends itself stays as it was with no audit entry, and what the owner or the clock ends is ended and told of later; a change made, or a rule's refusal, is no end; 130 contexts that can't let go keep no request from ending and no other context from being told, and are asked again only after a pause; and a request of a kind the core doesn't serve is not begun, and is ended.