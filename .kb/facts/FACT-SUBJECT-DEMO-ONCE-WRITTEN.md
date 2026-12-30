---
title: What the core writes once at its first start
status: active
fact_kind: subject
subject_key: demo.once_written_state
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
id: FACT-SUBJECT-DEMO-ONCE-WRITTEN
type: fact
---
The state that a core writes one single time, when it first starts on a database, and that a reset of the demo under a running core empties: the note that the grants' cutover ran. It isn't what the core writes at every start or on a schedule.