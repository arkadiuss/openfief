---
title: Given Go files in a directory, when they are counted, then tests and error checks are left aside
status: active
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T19:22:14.000Z'
id: SCEN-tooling-core-count
type: scenario
---
Given Go files with tests among them and functions that check errors and branch otherwise, when they are counted, then the lines of the files outside tests are summed and only functions with three or more branches or loops other than error checks are counted.