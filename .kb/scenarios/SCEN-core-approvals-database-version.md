---
title: A kind of approval on an old PostgreSQL
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T07:16:27.477Z'
id: SCEN-core-approvals-database-version
type: scenario
---
Given a PostgreSQL 16, when the core starts with a kind of approval configured, then it refuses to and names the version it needs; with no kind configured, or on 17 or newer, it starts.