---
title: The contract says which rule refused a request and why an approval was not taken
status: active
sourceFile: internal/identity/connectapi/approvals_internal_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:36:09.069Z'
id: TEST-identity-approval-connectapi-mapping
type: test
---
Pure: a request refused by a rule carries the rule, one whose approval was not taken is open with the rule and the reason, and every state has its contract value.