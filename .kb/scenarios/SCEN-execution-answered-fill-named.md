---
title: Given a fief with a fill the owner answered for, when they approve it again without naming the fill, then it stays suspended
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:06.970Z'
id: SCEN-execution-answered-fill-named
type: scenario
---
Given a suspended fief a kept fill of which the owner said isn't its, when the owner approves it again and names no fill or another, then it stays suspended; when the approval names it, then the fief is active and the approval is kept with the answer.