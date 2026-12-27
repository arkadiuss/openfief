---
title: The Simulated Broker's Fills In The Ledger
status: active
fact_kind: subject
subject_key: ingest.simulated_fills
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
id: FACT-SUBJECT-INGEST-SIMULATED-FILLS
type: fact
---
The import that brings the executions of the simulated broker's account into the ledger as buys and sales, on a core that trades there: its schedule, its statement and the keys of its transactions. It isn't the gateway's booking of the same executions to their fiefs, nor how the two count together (core.imported_fills).