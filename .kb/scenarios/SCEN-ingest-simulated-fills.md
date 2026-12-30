---
title: Given fills at the simulated broker, when they are imported, then the ledger has what the broker says
status: active
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T10:29:07.000Z'
id: SCEN-ingest-simulated-fills
type: scenario
---
Given a year of trades at the simulated broker, when they are imported, then the ledger has the broker's cash and units, and a second import changes nothing. Given a statement with a fill that can't be read, then nothing of it is imported. Given a database without the demo's marker, or a demo whose past is still being played, then the job asks the broker nothing; once the past is complete, then it does.