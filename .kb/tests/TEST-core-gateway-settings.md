---
title: The gateway runs on while its settings conflict
status: active
sourceFile: cmd/core/gatewaysettings_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T02:23:28.166Z'
id: TEST-core-gateway-settings
type: test
---
On PostgreSQL and the simulated broker: the variables are read, and with a conflict a core with an order open takes and sends nothing new, books a fill, compares the account, and a kill cancels the order; the sale and a cancel go out, and the order that waited once the settings are mended.