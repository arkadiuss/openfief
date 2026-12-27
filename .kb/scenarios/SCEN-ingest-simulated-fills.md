---
title: Given fills at the simulated broker, when they are imported, then the ledger has what the broker says
status: active
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
id: SCEN-ingest-simulated-fills
type: scenario
---
Given a year of trades at the simulated broker, when they are imported, then the ledger has the broker's cash and units, and a second import changes nothing. Given a statement with a fill that can't be read, then nothing of it is imported. Given a database without the demo's marker, then the job does nothing.