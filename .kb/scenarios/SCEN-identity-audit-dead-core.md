---
title: A core dies while it writes an entry
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:27:50.774Z'
id: SCEN-identity-audit-dead-core
type: scenario
---
Given a core that dies while it writes an entry
When the next core runs
Then it writes the entry within seconds, once.