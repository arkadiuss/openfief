---
title: Slow and hung consumers leave the owner a connection
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:06:03.012Z'
id: SCEN-identity-approval-calls-bounded
type: scenario
---
Given a process that may run four calls at once, for three kinds. Twenty decisions whose consumers are slow all go through, never more than four calls at once and two of one kind. The owner can sign in and remove a passkey while calls of all kinds hang.