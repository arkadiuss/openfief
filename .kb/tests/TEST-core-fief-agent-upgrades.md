---
title: An upgrade of a fief's agent is entered once and changes nothing else
status: active
sourceFile: cmd/core/fiefupgrades_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's brief of that day
  recorded_at: '2026-12-26T15:36:56.137Z'
id: TEST-core-fief-agent-upgrades
type: test
---
Rounds over a fief whose agent's plugin changes: a change of its grants, an upgrade, an older sight of it, an upgrade while no agent may run, plugins that aren't known, another install, and a fief that is over; a proposed fief and one approved before images were kept; and eight cores at once after an upgrade that couldn't be told.