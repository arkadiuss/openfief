---
title: The audit log is back after an outage
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:48.559Z'
id: SCEN-identity-audit-log-catches-up
type: scenario
---
Given entries that failed to be written several times while the audit log was away
When the log is back
Then they are written within seconds, in the order of their jobs
And no entry made meanwhile is written before them.