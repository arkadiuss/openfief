---
title: Unit tests of the account form and the words for an unset fee rule and a zero one
status: active
sourceFile: internal/views/ui/values_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T10:43:10.944Z'
id: TEST-views-ui-fee-rule-set
type: test
---
Fills in an account's form from no fee rule, one that charges nothing, a minimum alone and a conversion alone, and posts it back: no rule shows empty fields and stays unset, a rule that charges nothing shows a rate of 0 and is saved as it was; and checks that the account's page says of the first that none is set and of the second that nothing is charged.