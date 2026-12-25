---
title: The owner gives and ends a thesis grant
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on who sees what of a fief, 2026-12-24
  recorded_at: '2026-12-24T20:15:04.037Z'
id: SCEN-identity-thesis-grant-given
type: scenario
---
Given a script token, a view plugin or a viewer without a thesis grant, when the owner gives one of an account, a sleeve or the household, then it is stored with an audit entry of the thesis grant's own action in one transaction and passed on to the authorization model. Given the audit log refuses the entry, then no grant is stored. Given the owner ends it, or its holder or target is gone, then it ends with an entry of its own.