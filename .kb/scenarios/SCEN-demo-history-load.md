---
title: A history that broke off starts over
status: active
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
id: SCEN-demo-history-load
type: scenario
---
Given a demo whose agent's history isn't complete, when it is loaded with a history to follow, then it is emptied and loaded again and the marker says that the history isn't complete. Given one whose history is complete, then nothing is emptied. Given a load that no history follows, then the marker says nothing of one.