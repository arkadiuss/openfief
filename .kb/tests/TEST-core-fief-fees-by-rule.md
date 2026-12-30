---
title: Unit tests of the fees of a fief by its account
status: active
sourceFile: cmd/core/fiefconnections_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T10:43:05.796Z'
id: TEST-core-fief-fees-by-rule
type: test
---
Asks for the fee schedule of fiefs on connected accounts, on accounts with a fee rule and on accounts without one: a connected account's own fees, the rule's minimum, its rate with the conversion, nothing for a rule set to zero, and a failure that names the owner's rule while none was set or it can't be read; and checks in which lease currencies each rule can tell the fees.