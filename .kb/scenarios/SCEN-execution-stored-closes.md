---
title: Given Tuesday's close isn't stored, when Tuesday is valued, then it waits until the close or a later one is in
status: active
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T01:46:11.860Z'
id: SCEN-execution-stored-closes
type: scenario
---
Given Tuesday's close isn't stored, when Tuesday is valued on Wednesday, then it waits. Given Wednesday has no close and Thursday has one, when Wednesday is valued, then it takes Tuesday's. Given more checks at once than the pool has connections, when they run, then all of them finish.

Amounts and instruments are synthetic.