---
title: The audit log refuses one entry while others wait for an outage
status: active
origin:
  kind: agent
  ref: Coordinator session's decision on an audit entry the log refuses, 2026-12-25
  recorded_at: '2026-12-25T15:30:55.917Z'
id: SCEN-attention-audit-entry-refused
type: scenario
---
Given an audit entry that the log refuses for what it says
And another that waits because the log is away
When the attention checks run
Then the item counts both
And says that the log refuses one, which is a fault in OpenFief and no outage, with its reason in the core's log.