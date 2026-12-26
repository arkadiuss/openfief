---
title: An order's request ends with it
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:20:45.005Z'
id: SCEN-execution-order-request-ends
type: scenario
---
Given an order that was put before the owner, when its intent is released by a withdrawal, an expiry or a kill, or the fief becomes manual, then its request ends at once, and when the owner denies one just before the fief becomes manual, the intent stays.