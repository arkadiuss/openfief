---
title: No amounts worked in the composition root
status: active
fact_kind: subject
subject_key: tooling.archtest_root_amounts
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
id: FACT-SUBJECT-tooling-archtest-root-amounts
type: fact
---
The architecture tests fail for code in cmd/core, tests and the demo's files aside, that computes with or compares money, quantities or decimals, unless a list names the function and what it does.