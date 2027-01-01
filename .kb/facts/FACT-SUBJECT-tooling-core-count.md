---
title: CI shows the composition root's two counts
status: active
fact_kind: subject
subject_key: tooling.core_count
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T19:22:14.000Z'
id: FACT-SUBJECT-tooling-core-count
type: fact
---
CI shows, for cmd/core, its lines outside tests and its functions with three or more branches or loops, error checks aside, with no ceiling on either.