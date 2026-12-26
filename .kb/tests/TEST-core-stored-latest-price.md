---
title: The latest stored price, over PostgreSQL
status: active
sourceFile: cmd/core/fiefprices_stored_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240, D-243 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T23:58:02.000Z'
id: TEST-core-stored-latest-price
type: test
---
With nothing stored, with closes of yesterday and tomorrow, and once the last close is long ago; and the symbols of an ISIN the demo has and of one it doesn't.