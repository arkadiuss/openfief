---
title: Integration tests of a fief's account over PostgreSQL
status: active
sourceFile: cmd/core/fiefaccount_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T08:57:52.229Z'
id: TEST-core-fief-accounts
type: test
---
Proposes and approves fiefs with one, several and no account in the sleeve, tries to move one in the domain and in the database, checks the account's cash against its fiefs' rows, races approvals and a raise from two sleeves for one account's cash, reads the gateway's accounts from the store and migrates fiefs stored without one.