---
title: A signature approves one exact request
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:43.593Z'
id: SCEN-identity-approval-binds-content
type: scenario
---
Given two requests that differ in one part only, such as a letter of the content, the subject, the kind, the ID or the expiry, or one request asked to be signed twice, when their challenges are made, then no two are alike, so an assertion for one approves no other.