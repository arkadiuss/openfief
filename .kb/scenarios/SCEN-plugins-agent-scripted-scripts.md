---
title: Given a fief, when the scripted agent wakes, then its script alone decides what it sends
status: active
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:21:57.000Z'
id: SCEN-plugins-agent-scripted-scripts
type: scenario
---
Given a fief that trades both ways, when the refusals script runs, then each intent is denied by the rule it is named after and by no other. Given a fief whose rules allow it, when the burst script runs, then it sends 50 buys that each fit alone and are worth at least two and a half leases together. Given two wakes with the same last day of closes, holdings and open intents, when the trade script runs in both, then it sends the same intents under the same IDs.