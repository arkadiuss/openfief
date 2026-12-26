---
title: The volume beside a stored close
status: active
sourceFile: internal/valuation/postgres/volume_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-94, D-161, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:27:11.477Z'
id: TEST-valuation-price-volume
type: test
---
Stores prices with a volume, zero and none on PostgreSQL, sends them again unchanged and changed, and reads them by every query, a range of days from the one source among them.