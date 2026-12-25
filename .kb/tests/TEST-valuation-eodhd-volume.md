---
title: Which EODHD days have a volume
status: active
sourceFile: internal/valuation/eodhd/volume_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:27:09.835Z'
id: TEST-valuation-eodhd-volume
type: test
---
Answers with volumes, none, zero, a negative one and days before a dividend and before splits, and checks which come through.