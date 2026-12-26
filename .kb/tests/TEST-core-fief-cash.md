---
title: What the accounts behind the fiefs have, over PostgreSQL
status: active
sourceFile: cmd/core/fiefcash_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-238, D-243, D-248, D-280 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T06:48:52.000Z'
id: TEST-core-fief-cash
type: test
---
An account that had cash before and got a deposit since matches the broker after a fief traded on it; what a buy and a sale take from the sleeve's cash; which accounts a sleeve has; a lease above the real cash; a trade in a trading account's ledger; and booked fills on an account without a connection.