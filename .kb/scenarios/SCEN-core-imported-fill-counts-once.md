---
title: Given a booked fill, when an import brings it too, then the account has it once
status: active
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
id: SCEN-core-imported-fill-counts-once
type: scenario
---
Given a fill that the gateway booked, when an import brings it under its execution ID, with its fee in the trade or as a transaction of its own, then the account's cash stays and its comparison with the broker finds nothing. Given the import comes first, then the account's cash isn't told until the fill is booked, and then it counts once. Given the import names another ID or other units, then the cash isn't told and the comparison fails.