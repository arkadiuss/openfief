---
title: A passkey removed as it signs in
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:06:33.434Z'
id: SCEN-identity-login-with-use
type: scenario
---
Given a login whose assertion was verified. When the passkey is removed before the session is stored, there is no session. When the removal comes just after, it ends the session.