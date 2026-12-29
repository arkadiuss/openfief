---
title: A database error is logged by its SQLSTATE
status: active
origin:
  kind: agent
  ref: Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29
  recorded_at: '2026-12-29T18:43:10.000Z'
id: SCEN-kernel-log-names-sqlstate
type: scenario
---
Given a database error whose text quotes a row, when the core logs it, then the line names the error's type and its SQLSTATE and no value. A code that is not a SQLSTATE is left out.