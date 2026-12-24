---
title: Table tests of the six built-in rules and NewPolicy
status: active
sourceFile: internal/execution/rules_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-243 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the rule types and its ruling that a price band with no current quote denies (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T10:25:49.722Z'
id: TEST-execution-rules
type: test
---
Evaluates each rule at, just inside and just past its limit, to buy and to sell, and with zero, negative, missing and foreign-currency values: an instrument on and off the list, an intent with and without a limit, a limit at both edges of the band with a quote from the open session, the last close, one too old and none, intents at the edge of the window, a buy at what the lease has available, a sale at the units not reserved, and a turnover at the minimum. Refuses missing, unreadable, out-of-range and unknown parameters, both when the policy is made and when it is evaluated, and checks that a policy names every rule that matched and its version. Checks that a decision has the quote its price band used.