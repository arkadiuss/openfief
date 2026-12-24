---
title: A context hangs after it had the check of its commit run early
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T05:39:34.157Z'
id: SCEN-identity-approval-use-limited
type: scenario
---
Given a context that uses an approval, runs SET CONSTRAINTS ALL IMMEDIATE against its contract and then hangs, when the owner removes the passkey, then the removal goes through once the context's time is up, and nothing the context did is kept.