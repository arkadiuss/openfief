---
title: An approval's challenge covers every part of the request, and each step is allowed only from the right state and before the expiry
status: active
sourceFile: internal/identity/approval_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:42.406Z'
id: TEST-identity-approval-domain
type: test
---
Pure: the challenge against a hash computed outside the code, and changing with every part of the request and the nonce; the bounds of a request's names, content and times; a kind's lifetime with and without the consumer's own end; every step from every state, at a microsecond before the expiry and at it; what a decided and a used approval record; a use refused for another content, format, subject or kind; and a signature missing any part.