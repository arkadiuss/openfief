---
title: Nobody but the owner approves
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:39.249Z'
id: SCEN-identity-approval-owner-passkey-only
type: scenario
---
Given an open request, when a viewer, a demo session, a revoked session or a page on another origin asks for it or decides on it, then it is refused; when the owner signs with a passkey that was removed or disabled, belongs to another host, didn't verify the owner or whose counter went back, then it is refused, the log says so and the request stays open; when the owner signs with a passkey that works, it is approved. The owner may deny it without a passkey.