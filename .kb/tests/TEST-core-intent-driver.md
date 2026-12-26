---
title: The driver of the intents that wait
status: active
sourceFile: cmd/core/intentdriver_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26
  recorded_at: '2026-12-26T03:25:05.000Z'
id: TEST-core-intent-driver
type: test
---
Over PostgreSQL, an intent whose fief's scope expires while it awaits the owner; with scripted lists, intents whose fief's rules can't be read, beside an owner's sale and an intent whose rules can.