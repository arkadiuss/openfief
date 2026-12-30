---
title: Contract test of an account's fee rule that is unset, zero and kept
status: active
sourceFile: internal/ingest/connectapi/accounts_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T10:43:09.068Z'
id: TEST-ingest-fee-rule-set
type: test
---
Over the generated AccountService client, updates an account with no fee rule and reads none back, sets a rule that charges nothing and reads that rule back with its zeros, then updates the account without naming a rule and checks that the zero rule is still there.