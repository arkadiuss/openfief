---
title: The UI has words for every rule that refuses a signed request
status: active
sourceFile: internal/views/ui/refusals_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-211 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T19:28:30.000Z'
id: TEST-ui-every-refusal-has-words
type: test
---
Each rule of approvals.RefusalRules says on the page what it means and that nothing was done; and a test of cmd/core compares that list with the rules the fiefs and the orders refuse by.