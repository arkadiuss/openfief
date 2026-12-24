---
title: The core announces each new passkey once and keeps the notice from the new passkey's own session
status: active
sourceFile: cmd/core/newpasskeys_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:17.480Z'
id: TEST-core-new-passkeys
type: test
---
Under task test:pg, over the core's servers: a passkey from the command line's link, one added in a session and one through a signed link each raise one item with name, host, time and way; a session of the new passkey can't settle it, one of an older passkey can; the item outlives the passkey's removal; a demo session and a script token read none.