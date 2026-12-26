---
title: A fief's change that reaches SpiceDB late writes what is stored by then
status: active
origin:
  kind: agent
  ref: The security review's finding on placing a fief, 2026-12-24
  recorded_at: '2026-12-25T13:27:44.985Z'
id: SCEN-identity-fief-placed-late
type: scenario
---
Given a fief whose agent a later change ended, when the write for an earlier change runs after it or beside it, then SpiceDB holds no agent of that fief.