---
title: PostgreSQL test of manual mode in a core that doesn't serve it
status: active
sourceFile: cmd/core/manualmode_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-291 and D-269 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 to refuse manual mode where the core doesn't serve it
  recorded_at: '2026-12-30T13:17:21.842Z'
id: TEST-core-fief-manual-not-served
type: test
---
On a real PostgreSQL store, over fiefs that don't serve manual mode, asks for the account of a proposed fief in that mode, approves it in the mode, makes a suspended manual fief active again in it and raises a draft-only fief to it: each is refused with ErrManualNotServed by the rule manual_mode and changes nothing. The manual fief is suspended and made active again as draft-only, and leaving its mode as it is fails nowhere.