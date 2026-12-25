---
title: An order isn't at the broker what was sent
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the voided approvals, 2026-12-25
  recorded_at: '2026-12-25T11:44:01.224Z'
id: SCEN-fiefs-order-difference
type: scenario
---
Given a suspended fief with an order that has other terms at the broker, when the owner is asked to make it active again, then they read the units and the limit it was sent with and no amount that is missing.