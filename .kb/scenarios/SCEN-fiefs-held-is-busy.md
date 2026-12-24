---
title: Another transaction holds the fief
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T17:03:28.588Z'
id: SCEN-fiefs-held-is-busy
type: scenario
---
Given a fief that another transaction holds, when the owner approves a change of it, then they are told that it is busy and the request waits; and once the fief is free, the same request can be approved.