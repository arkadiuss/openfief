---
title: Given an approved fief, when agents may run and its agent is the install it was approved for, then the core makes it active
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review findings on the items of an approved fief, 2026-12-26
  recorded_at: '2026-12-26T14:54:49.000Z'
id: SCEN-core-fief-activation
type: scenario
---
Given an approved fief, when agents may run, then the core makes it active within seconds. Given the agents are switched off, then it waits, and is closed seven days after its approval. Given its agent's plugin was installed again or uninstalled since, then it never becomes active and the owner is told, and told also when the fief was active already. Given an approved fief that isn't active after 15 minutes, or was closed because it never was, then the owner is told. Given a core that has just started and hasn't read the installed plugins, then neither of those items changes. Given two cores and something that forbids it at the same moment, then the fief becomes active once or not at all.