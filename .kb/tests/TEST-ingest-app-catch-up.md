---
title: While a connector has more to deliver its next sync follows at once, and catching up ends
status: active
sourceFile: internal/ingest/app/catchup_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md'
  recorded_at: '2026-12-29T18:39:37.000Z'
id: TEST-ingest-app-catch-up
type: test
---
Runs the scheduler over in-memory fakes with a fixed clock and a recorded pause: to the end, a sync without progress, ten in a row, a failure and its retry, a claim taken in between, a sync by hand and a core that stops.