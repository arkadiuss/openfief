---
title: The upgrade chains the entries an install has and changes none
status: active
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:27.053Z'
id: SCEN-identity-audit-chain-upgrade
type: scenario
---
Given an install with audit entries from before the chain, when it is upgraded, then every entry keeps its ID, time, actor, action, outcome, references and job, they form a chain in the order of their IDs, each marked as chained by the upgrade, new entries follow them, and the log is as append-only as before.