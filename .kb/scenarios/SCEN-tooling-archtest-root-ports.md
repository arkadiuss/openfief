---
title: Given a type in cmd/core that answers a context's port, when the architecture tests run, then they fail unless a list names it
status: active
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
id: SCEN-tooling-archtest-root-ports
type: scenario
---
Given a type in cmd/core, by value, by pointer, by embedding or behind the demohistory build tag, that implements an interface of a context's app package, when the architecture tests run, then they name it with that interface. Given a type that implements only a domain package's interface, then they pass. Given a listed break that no longer happens, then they fail.