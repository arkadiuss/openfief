---
title: Given a demo whose past is still played, when the core runs, then its trading's loops wait
status: active
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the end-to-end trial in which a serving core ended the wakes of the played history, 2026-12-31
  recorded_at: '2026-12-31T15:25:19.000Z'
id: SCEN-core-demo-past-awaited
type: scenario
---
Given a demo's core, when the marker isn't there or says that the past isn't complete, then no loop of the trading runs. When it is complete, or the marker knows of none, then they run, and stop once the demo is loaded again. When that can't be read, then they go on as they were. When a job that looks at a fief, runs or stops a wake, forgets old ones or ends expired approvals comes up before that, then it ends and changes nothing, a wake that the past runs goes on, and the Inbox's checks don't run. Once the past is complete, then the same core trades, without a restart and with nothing of the past overdue. Given a core that isn't a demo's, then nothing is waited for.