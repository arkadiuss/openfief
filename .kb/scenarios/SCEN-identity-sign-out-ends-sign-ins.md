---
title: Somebody signs in as the owner signs out everywhere
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T05:22:20.976Z'
id: SCEN-identity-sign-out-ends-sign-ins
type: scenario
---
Given a login or an enrollment link in use whose session is stored and not committed, when the owner signs out everywhere, then the sign-out waits for it and ends its session too; and when that sign-in hangs, then it is ended after a few seconds and the sign-out goes through.