---
title: The owner cancels a sale that only the broker knows of
status: active
origin:
  kind: agent
  ref: Coordinator session's brief of small corrections after a review of the order gateway, 2026-12-25
  recorded_at: '2026-12-25T14:58:14.758Z'
id: SCEN-core-audit-cancel-names-the-order
type: scenario
---
Given a sale of the owner's that is open at the broker and stored nowhere
When the owner cancels it
Then the audit entry names the account and the order by its reference.