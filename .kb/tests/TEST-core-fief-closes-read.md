---
title: What is read to value fiefs over PostgreSQL
status: active
sourceFile: cmd/core/fiefvaluereads_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's message with a review of the fief's page, whose third point measured the time to list fiefs, under author decisions D-94, D-112 and D-246 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T15:46:19.535Z'
id: TEST-core-fief-closes-read
type: test
---
Counts the reads of prices and of their checks while three fiefs are listed and while the drawdown watch makes its rounds, disputes and acknowledges a close between two lists, and fails a read of the checks. Asks for a close 60 days after the only one there is, alone and under one request, disputed and acknowledged, and values a fief by it. Stores a Saturday's price after a Friday's close, and values a fief that bought more on a market without a calendar for up to eight days.