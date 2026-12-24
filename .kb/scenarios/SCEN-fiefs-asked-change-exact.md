---
title: The lease changed while the request waited
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the first kinds of approval, 2026-12-24
  recorded_at: '2026-12-24T14:35:35.209Z'
id: SCEN-fiefs-asked-change-exact
type: scenario
---
Given a request to raise a lease from 5000 to 6000 PLN, when the lease is lowered to 4000 and the owner then approves the request, then the lease stays 4000 and the request has ended.