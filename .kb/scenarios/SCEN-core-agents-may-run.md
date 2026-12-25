---
title: No agent runs unless everything that limits it holds
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on an agent's rights, 2026-12-24
  recorded_at: '2026-12-24T16:53:22.129Z'
id: SCEN-core-agents-may-run
type: scenario
---
Given a core over the grants table, or the one switch or the Agents toggle off, or a setting or a SpiceDB that can't answer, when something asks whether agents may run, then the answer is no and says which of these it is. Given the switch and the toggle on and a SpiceDB that answers, then it is yes.