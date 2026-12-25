---
title: Agent trading's items over what the ledger and the gateway store
status: active
sourceFile: cmd/core/fiefattention_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T19:31:16.418Z'
id: TEST-core-fief-attention
type: test
---
A direct trade, a shortage, orders nobody can account for, a broker cut off, a kill and a fief suspended again, each fill that is kept, a fill after its fief, a report without a side, and words for each cause there is, over PostgreSQL and the simulated broker.