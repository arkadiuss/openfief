---
title: Reading a list of bond lots
status: active
sourceFile: internal/ingest/lotlines_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:35:29.820Z'
id: TEST-ingest-lot-lines
type: test
---
Table tests over lines that are right, wrong, repeated, empty and too many, over the tables of the bond service in each way a browser copies them, over lots that repeat or replace an entered one, and over the terms a lot replaces.