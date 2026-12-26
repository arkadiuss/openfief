---
title: Given active, suspended and closed fiefs, when the wakes ask for them, then they get the first two, with the horizon of each thesis's latest version
status: active
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T12:47:37.000Z'
id: SCEN-core-fiefs-followed
type: scenario
---
Given a fief whose thesis is edited from long to short term, when the wakes read it, then its horizon is short term. Given an active fief whose thesis can't be read, then reading it fails; given a closed one, then its state is told without a horizon.