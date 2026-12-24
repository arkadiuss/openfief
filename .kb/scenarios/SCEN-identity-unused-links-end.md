---
title: Shutting someone out ends the links they kept
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:06:30.959Z'
id: SCEN-identity-unused-links-end
type: scenario
---
Given an owner with two passkeys and unused links signed by each, an unused invitation signed by each and one link of the command line's. When the owner removes the second passkey, the owner's links are cancelled whoever signed them, and so is the invitation it signed; the other invitation and the command line's link still work. When the owner signs out everywhere instead, the owner's links are cancelled and every invitation still works.