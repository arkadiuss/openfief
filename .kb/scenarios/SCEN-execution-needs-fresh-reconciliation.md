---
title: Given a reconciliation older than the limit, when an agent sends an intent, then it is refused
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:19:01.080Z'
id: SCEN-execution-needs-fresh-reconciliation
type: scenario
---
Given an account never reconciled, or whose last completed reconciliation is older than the limit, also when one failed since, when an agent sends an intent, then it is refused and nothing is stored, and a routed intent's order waits; a cancel goes through all the while.