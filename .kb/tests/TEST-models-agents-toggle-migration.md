---
title: The migration that turns an earlier Agents toggle off
status: active
sourceFile: internal/modelrouter/postgres/store_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
id: TEST-models-agents-toggle-migration
type: test
---
On PostgreSQL: a stored Agents toggle is gone after the migration of the version from which agents run, the Ask box's stays, and migrating again leaves the owner's own later one on.