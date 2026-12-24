---
title: A rule refuses after the signer is gone
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:30:26.351Z'
id: SCEN-identity-approval-refusal-stands
type: scenario
---
Given an open request that the owner signs, when the passkey is removed or the session signed out while the context checks its rules, and a rule then refuses, then the request stays open and nothing the context wrote is kept.