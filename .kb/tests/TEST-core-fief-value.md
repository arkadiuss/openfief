---
title: A fief's value, its peak and its drawdown limit over stored closes
status: active
sourceFile: cmd/core/fiefvalue_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-26T03:44:58.994Z'
id: TEST-core-fief-value
type: test
---
Runs the check of the drawdown limit on PostgreSQL over stored closes, cross-check prices and the simulated venue: at and past the limit, after a restart, many at once, with each reason a value is unknown, and with closes, acknowledgements and sweeps that come late. A fall by a close that is too old, or of a market without a calendar.