---
title: Given a reconciliation older than the limit, when an agent sends an intent, then it is refused
status: active
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:35:05.316Z'
id: SCEN-execution-needs-fresh-reconciliation
type: scenario
---
Given an account never reconciled, reconciled longer ago than the limit, or whose latest reconciliation failed, when an agent sends an intent, then it is refused and nothing is stored, and a routed intent's order waits; a cancel goes through all the while.