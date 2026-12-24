---
title: An approval makes one change, the one signed
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:44.570Z'
id: SCEN-identity-approval-used-once
type: scenario
---
Given an approved request, when the consumer uses it for another content than the one signed, then it is refused and nothing changes; when it uses it for that content, then the change is made; and when it, or another consumer at the same time, uses it again, then it is refused. A change that fails leaves the approval to use.