---
title: A grant that SpiceDB missed is there again without a restart
status: active
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:13.376Z'
id: SCEN-core-spicedb-repaired
type: scenario
---
Given a running core whose change of a grant or a placement failed to reach SpiceDB, when SpiceDB answers again, then a reconcile follows within about a quarter of a minute. Given one that another process or a crash lost, then it follows within about five minutes.