---
title: The owner settles an order that may be open or filled
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:23.893Z'
id: SCEN-execution-settling-needs-proof
type: scenario
---
Given an order the broker's list doesn't show yet, one whose fills nobody reported, and one the broker forgot in an account that has exactly what its ledger says, when the owner settles each, then the first is refused as it may be open, the second as a fill may be missing, and only the third gives its money back.