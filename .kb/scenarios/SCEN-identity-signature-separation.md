---
title: A signature is good for one thing
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:26.188Z'
id: SCEN-identity-signature-separation
type: scenario
---
Given an approval, a new passkey and a link the owner may sign in one session, when the signature or the ceremony of one is used for another, then it is refused and nothing is stored.