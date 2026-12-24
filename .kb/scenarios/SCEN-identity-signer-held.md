---
title: A session that ends stops what it signed
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:27.035Z'
id: SCEN-identity-signer-held
type: scenario
---
Given a new passkey or a link the owner just signed, when every session is signed out before it is stored, then it is refused and nothing is stored.