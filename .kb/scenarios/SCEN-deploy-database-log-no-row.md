---
title: A statement that fails leaves no row in the database's log
status: active
origin:
  kind: agent
  ref: Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29
  recorded_at: '2026-12-29T18:43:10.000Z'
id: SCEN-deploy-database-log-no-row
type: scenario
---
Given the database OpenFief ships, when a statement breaks a constraint, then PostgreSQL's log holds neither the statement nor its row, and it still holds the server's starts and checkpoints.