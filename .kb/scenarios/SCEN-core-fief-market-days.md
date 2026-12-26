---
title: Given a fief on the simulated venue, when its wakes ask for its market, then they get its closes and whether the day's prices are stored
status: active
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T10:55:50.000Z'
id: SCEN-core-fief-market-days
type: scenario
---
Given a fief that holds one instrument and may trade another, both on the simulated venue, when a close of the day is stored of the first alone, then the day's prices haven't arrived, and once both have one they have. Given an instrument the venue doesn't trade among them, then no session is told.