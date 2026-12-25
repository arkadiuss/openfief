---
title: An order is settled after the suspension failed
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:10.706Z'
id: SCEN-execution-settling-suspends
type: scenario
---
A comparison finds that nobody can account for an order, and suspending its fief fails. The owner settles the order: while the suspension still fails nothing is settled, and then both are stored in one step.