---
title: The core runs the wakes over what it makes
status: active
sourceFile: cmd/core/agentwakes_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-211 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T19:28:30.000Z'
id: TEST-core-wakes-served
type: test
---
The trading as serve makes it over PostgreSQL with a fief that became active: its wake on River, with the audit entries, and the same with one connection left in the pool; and a core that begins to stop while an agent is awake.