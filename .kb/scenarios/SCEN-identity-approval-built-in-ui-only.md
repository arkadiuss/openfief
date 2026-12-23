---
title: Only the built-in UI reaches the ApprovalService
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:35:58.811Z'
id: SCEN-identity-approval-built-in-ui-only
type: scenario
---
Given a view plugin that serves no browser, a connector or anything else that is not the built-in UI, when it calls any method of the ApprovalService, whatever session it brings, then it is refused.