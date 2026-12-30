---
title: A demo load that broke off, and loaders that take turns
status: active
sourceFile: cmd/demo-seed/load_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
id: TEST-demo-seed-broken-off
type: test
---
A load ends after it marked the database. The next day's load then loads the whole dataset, instead of adding the prices since to an empty demo. A marker that doesn't say whether its load was complete leaves the demo as it is. A loader waits while another holds the demo's lock, and nobody can take it while the loader works.