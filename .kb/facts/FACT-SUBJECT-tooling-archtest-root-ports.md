---
title: No port answered in the composition root
status: active
fact_kind: subject
subject_key: tooling.archtest_root_ports
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
id: FACT-SUBJECT-tooling-archtest-root-ports
type: fact
---
The architecture tests fail for a type in cmd/core, tests aside, that implements an interface a context's app package declares, unless a list names the type with every such interface.