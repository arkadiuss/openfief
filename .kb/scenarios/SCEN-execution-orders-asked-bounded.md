---
title: One fief sends many orders
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:20:46.918Z'
id: SCEN-execution-orders-asked-bounded
type: scenario
---
Given a fief with ten orders before the owner, when it sends more, then these wait without a request until one of the ten is decided, another fief's order is asked about, and the owner is told of the first fief once one has waited two minutes.