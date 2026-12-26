---
title: A kill waits while the owner asks
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the reapproval, 2026-12-25
  recorded_at: '2026-12-25T02:33:57.336Z'
id: SCEN-fiefs-asking-locks
type: scenario
---
Given a change that has read the kills over a suspended fief and a kill that waits for it, when the owner asks to make that fief active again, then the change still gets the fief, the kill goes on after it, and the request is refused.