---
title: Table tests and made-up months of the simulated broker's account
status: active
sourceFile: internal/execution/app/simbroker/book_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:57:58.495Z'
id: TEST-execution-simulated-account
type: test
---
What an account with other orders waiting takes and refuses, and 200 made-up months of orders at made-up prices after which no account owes cash or units, even if every order that waits fills at its limit.