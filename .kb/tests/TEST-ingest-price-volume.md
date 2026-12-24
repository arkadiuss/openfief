---
title: The volume of a delivered price
status: active
sourceFile: internal/ingest/connectrpc/volume_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:27:08.290Z'
id: TEST-ingest-price-volume
type: test
---
Translates a price without a volume, with zero, whole and part units, and with volumes that are refused.