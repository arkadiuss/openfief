---
title: The audit chain's head leaves with the core's log once a day
status: active
origin:
  kind: agent
  ref: Proposal P-83 in docs/proposals/ (commit 1801253c, not decided), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:30:11.455Z'
id: SCEN-core-audit-head-daily
type: scenario
---
Given a core of one or several replicas, when a UTC day begins, or a core starts for the first time that day, then one line with the newest entry's ID and hash is in the core's log, and no more that day however often a core starts.