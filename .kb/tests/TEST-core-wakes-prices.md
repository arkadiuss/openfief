---
title: Scheduled wakes and the day's prices, and an agent that keeps failing
status: active
sourceFile: cmd/core/wakes_prices_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:33.247Z'
id: TEST-core-wakes-prices
type: test
---
Prices that come after the close, never, or from a source that is down; an agent that fails wake after wake, with a skipped wake among them, until one is done or its fief is over.