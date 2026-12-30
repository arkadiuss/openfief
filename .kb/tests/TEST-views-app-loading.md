---
title: A missing input counts as loading while its own source catches up
status: active
sourceFile: internal/views/app/loading_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'The author''s answer of 2026-12-29 about the first real deployment: data that wasn''t ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:31:59.000Z'
id: TEST-views-app-loading
type: test
---
Reads one account's and all accounts' status over a fixed set of sources that catch up.