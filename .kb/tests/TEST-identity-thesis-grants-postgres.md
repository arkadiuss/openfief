---
title: The thesis grants are stored apart from the accounts' grants
status: active
sourceFile: internal/identity/postgres/thesisgrants_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief on who sees what of a fief, 2026-12-24
  recorded_at: '2026-12-24T19:06:47.956Z'
id: TEST-identity-thesis-grants-postgres
type: test
---
Against a real PostgreSQL: a thesis grant is stored once while in force, listed and ended by holder and target, never ended before it was made, kept as history and given again, and neither table shows the other's.