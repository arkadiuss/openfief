---
title: The connection to the audit log hangs
status: active
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:40.321Z'
id: SCEN-identity-audit-log-hangs
type: scenario
---
Given an entry that waits in the outbox
When the connection the writer writes it over never answers
Then the writer gives the batch up
And writes the entry at its next look at the outbox.