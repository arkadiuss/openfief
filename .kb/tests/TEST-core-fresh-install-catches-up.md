---
title: A fresh install with an older EDO lot is valued through today after one due sync
status: active
sourceFile: cmd/core/catchup_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The author's report of 2026-12-29 on the first real deployment
  recorded_at: '2026-12-29T22:27:06.000Z'
id: TEST-core-fresh-install-catches-up
type: test
---
Runs the core on PostgreSQL with a connector over synthetic CPI and rates, enters an EDO0932 lot of 2022-09-01 and a newer one, ticks the scheduler once and reads the status and the Inbox while it catches up and after.