---
title: Given a migration fails, when the core tries again, then the log names the file
status: active
origin:
  kind: agent
  ref: Ground rule GR-12 and author decision D-161 in section 4 of docs/DESIGN.md, with the review of the core's start, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T23:04:29.000Z'
id: SCEN-core-names-failed-migration
type: scenario
---
Given the database refuses one of OpenFief's migrations, when the core tries again, then its log line has the schema and file of the migration and PostgreSQL's error code, and nothing of what the database said.