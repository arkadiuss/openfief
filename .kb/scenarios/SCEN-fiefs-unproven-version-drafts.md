---
title: Given an agent runs a version that passed no agent eval, when it would trade, then it only drafts
status: active
origin:
  kind: agent
  ref: Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's ruling on the scripted agent, 2026-12-26
  recorded_at: '2026-12-27T02:23:01.000Z'
id: SCEN-fiefs-unproven-version-drafts
type: scenario
---
Given OpenFief's scripted agent at the simulated broker, its image's digest in the core's setting, then it trades. When it is upgraded to an image that isn't named there, then its intents are refused as in draft_only, those not routed yet end when their turn comes, and the owner can give its fiefs no other mode. When it is lowered to draft_only, or the owner sells what the fief holds, then that goes through.