---
title: The watch over the fiefs' drawdown limits
status: active
sourceFile: cmd/core/drawdownwatch_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26
  recorded_at: '2026-12-31T15:19:33.578Z'
id: TEST-core-drawdown-watch
type: test
---
Over PostgreSQL, the prices of a held instrument stop for a week and come back; with scripted checks, a fief whose check fails from the start, one whose check stops working, and one whose swept gain has no value. One of two prices is late, by a day and by more than five trading days, while the other falls past the limit. A price that suspended a fief is corrected, and the fief stays suspended until the owner approves it again.