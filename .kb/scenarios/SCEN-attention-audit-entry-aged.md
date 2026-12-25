---
title: An audit entry waits for over a minute
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:53.555Z'
id: SCEN-attention-audit-entry-aged
type: scenario
---
Given an audit entry that has waited in the outbox for over a minute after a single failure
When the attention checks run
Then the item for an audit log that is behind counts it.