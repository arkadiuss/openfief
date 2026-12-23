---
title: Whatever the context does as it lets go, the owner's end stands
status: active
sourceFile: internal/identity/app/approvalcontainment_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T23:16:34.017Z'
id: TEST-identity-approval-containment-app
type: test
---
Over an in-memory store: a context that fails, panics, waits too long, returns too late or never returns, against each of a denial, a withdrawal, signing out everywhere and removing the passkey: the end stands, nothing can use the approval, and the context is asked again until it lets go, once; one that never returned is not asked for the same end meanwhile, nor for a third of its kind, and other kinds are; in the context's own call the same failures but the last fail that call; and a new request waits for what is owed for its subject.