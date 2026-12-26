---
title: A fief is approved with its rules
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the trading audit, 2026-12-25
  recorded_at: '2026-12-26T01:24:57.269Z'
id: SCEN-core-trading-audit-first-rules
type: scenario
---
Given a proposed fief
When the owner approves it with a rule set, and the same approval is applied again
Then the log has one entry of the approval and one of the rules, both naming the approval.