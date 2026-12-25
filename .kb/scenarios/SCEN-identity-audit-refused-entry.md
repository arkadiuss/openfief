---
title: The audit log refuses an entry for what it says
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:52.203Z'
id: SCEN-identity-audit-refused-entry
type: scenario
---
Given an entry whose action the audit log's table doesn't know
When it is written
Then the entries after it are written
And it waits in the outbox, and counts as waiting.