---
title: Given a fief with an order settled by hand, when the owner approves it again without naming the order, then it stays suspended
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:32.457Z'
id: SCEN-execution-settled-by-hand-is-named
type: scenario
---
Given a suspended fief two of whose orders the owner settled by hand, when the owner approves it again and names none, one or a third order, then it stays suspended; when the approval names both, then the fief is active and the approval is kept with both.