---
title: The core refuses a token of an earlier install and says why in the log
status: active
sourceFile: cmd/core/auth_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T17:15:34.000Z'
id: TEST-core-earlier-installs-token
type: test
---
The core's plugin callers over a fake API server that vouches for every token: one issued a second before the Plugin was created, one of that second and one a minute later, each shown twice, and what is logged.