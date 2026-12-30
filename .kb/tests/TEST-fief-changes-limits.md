---
title: What a change of a fief needs and how each limit refuses it
status: active
sourceFile: cmd/core/fiefchangeslimits_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-236, D-241, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on the review of the fief pages, 2026-12-30
  recorded_at: '2026-12-30T16:53:33.867Z'
id: TEST-fief-changes-limits
type: test
---
Sells part of a holding on PostgreSQL so that only the exit-fee reserve is short, and has the owner sign its restoring; changes settings while the value is unknown; asks for more approvals than an hour and than one kind may have.