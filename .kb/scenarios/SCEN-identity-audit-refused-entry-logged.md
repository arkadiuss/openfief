---
title: The audit log refuses an entry again and again
status: active
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:34.180Z'
id: SCEN-identity-audit-refused-entry-logged
type: scenario
---
Given an audit entry the log refuses by a constraint
When the core tries it twice
Then the core's log has one error with the job, the code and the constraint, and nothing of the entry
When the core restarts
Then its log says it again.