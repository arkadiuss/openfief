---
title: A kill between the asking and the signature
status: active
origin:
  kind: agent
  ref: Coordinator session's brief on what a kill and a sign-out end, 2026-12-25
  recorded_at: '2026-12-25T16:34:41.109Z'
id: SCEN-fiefs-kill-ends-requests
type: scenario
---
Given a request about a fief that the owner signs, when a kill covers the fief before the signature arrives, then the request has ended and the signature does nothing, also once the kill is cleared; a request about another fief, or to clear another kill, stays open.