---
title: The page shows the bytes that are signed
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:35:56.943Z'
id: SCEN-identity-approval-shown-is-signed
type: scenario
---
Given an open request, when the built-in UI reads it, then it gets the exact content that is signed and applied and its hash; when it begins an approval with the hash of another content, then it is refused before the owner signs.