---
title: The passkey of an approved order is removed
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:26.631Z'
id: SCEN-execution-order-approval-void
type: scenario
---
Given an approved order that wasn't tried yet, when the passkey that approved it is removed, then it is never sent and its intent is released, also while the voiding fails.