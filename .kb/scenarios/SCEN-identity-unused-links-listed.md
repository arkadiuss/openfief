---
title: The owner sees and cancels an unused link
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:06:32.354Z'
id: SCEN-identity-unused-links-listed
type: scenario
---
Given an unused link for another host. The settings show its host, its expiry and the passkey that signed it. The owner cancels it without a passkey check, and it no longer works. An invitation and the command line's link are not in that list.