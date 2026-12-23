---
title: Given the opinions set's ETF cases, when the model looks the world ETF up at the market-data connector, then it gets the demo's synthetic closes under DWLD or its synthetic ISIN
status: active
origin:
  kind: agent
  ref: 'Opinions eval code parts (D-230): T4 root cause and the ETF case, coordinator brief 2026-12-22'
  recorded_at: '2026-12-22T23:47:41.692Z'
id: SCEN-askbench-opinions-etf-quoted
type: scenario
---
Given the opinions set's cases on the Demo World ETF (O3, T3), when the model asks the market price tool for DWLD or its synthetic ISIN, then the bench's fake connector quotes it with the demo's own synthetic closes of the last 30 days, the latest the one the read API gives the holding; the eval's own connector, whose cases are not about it, does not list it.