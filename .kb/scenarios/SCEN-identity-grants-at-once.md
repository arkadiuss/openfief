---
title: Two changes of one grant at the same moment leave the model as the table says
status: active
origin:
  kind: agent
  ref: The security review's finding on grants changed at once, 2026-12-24
  recorded_at: '2026-12-25T01:17:00.684Z'
id: SCEN-identity-grants-at-once
type: scenario
---
Given a grant whose write to the authorization model is slow, when it is revoked, or its holder or target goes, before that write lands, in this core or another, then the model holds nothing of it once both are done. Given one that is revoked and given again, then the model holds it. Given a reconcile in progress, when another process gives a new grant, then the model holds that grant from then on.