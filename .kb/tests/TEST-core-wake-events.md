---
title: What the agents' wakes are told of the fiefs and the gateway, over PostgreSQL
status: active
sourceFile: cmd/core/wakeevents_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-242, D-244, D-260 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on what agents are told of, 2026-12-26
  recorded_at: '2026-12-26T03:42:10.000Z'
id: TEST-core-wake-events
type: test
---
A fief activated and approved again, a fill, an intent past its lease, an approval, a denial and a lowered mode, a breach, a kill over several fiefs, and an event that can't be told or stored.