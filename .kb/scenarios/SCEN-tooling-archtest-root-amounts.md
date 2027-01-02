---
title: Given arithmetic on an amount in cmd/core, when the architecture tests run, then they fail unless a list names it
status: active
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
id: SCEN-tooling-archtest-root-amounts
type: scenario
---
Given a function of cmd/core that sums or compares money, a quantity or a decimal, when the architecture tests run, then they name the function and the operation. Given one that only reads, makes or shows an amount, or a demo's file, then they pass. Given a listed break that no longer happens, then they fail.