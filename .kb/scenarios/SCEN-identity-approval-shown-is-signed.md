---
title: The page approves the request it shows
status: active
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:29:51.823Z'
id: SCEN-identity-approval-shown-is-signed
type: scenario
---
Given an open request, when the built-in UI reads it, then it gets the exact content that is signed and applied; when it begins an approval with a digest of another ID, kind, subject, content format, content or expiry than the request's, then it is refused before the owner signs.