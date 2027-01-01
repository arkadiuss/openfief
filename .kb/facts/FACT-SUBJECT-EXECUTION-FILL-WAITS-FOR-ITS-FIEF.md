---
title: Fill of a fief whose account can't be read
status: active
fact_kind: subject
subject_key: execution.fill_waits_for_its_fief
origin:
  kind: agent
  ref: D-291 and D-247 in section 4 of docs/DESIGN.md, with the review of the owner's fee rule as the coordinator session relayed it, 2026-12-30
  recorded_at: '2026-12-30T16:48:01.486Z'
id: FACT-SUBJECT-EXECUTION-FILL-WAITS-FOR-ITS-FIEF
type: fact
---
A fill of a fief's order handed in while the core can't read which account the fief is on. It is not a fill whose fee schedule can't be read, which is booked unchecked.