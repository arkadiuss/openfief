---
title: Fiefs Reinstalled Agent Is Another Agent
status: active
fact_kind: subject
subject_key: fiefs.reinstalled_agent_is_another_agent
origin:
  kind: agent
  ref: design-decisions:D-307#5
  recorded_at: '2026-12-31T19:28:20.000Z'
id: FACT-SUBJECT-FIEFS-REINSTALLED-AGENT-IS-ANOTHER-AGENT
type: fact
---
What D-307 decides on this: A reinstalled agent is another agent: the orders the earlier install sent that haven't reached a broker are refused and their reservations released, and the owner's own sale isn't touched.