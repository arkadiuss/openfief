---
title: Each step of an approval is in the audit log
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:43.972Z'
id: SCEN-identity-approval-audited
type: scenario
---
Given a request, when it is made, approved, denied, used, superseded, withdrawn or expires, then the log has one entry of that step naming the approval by ID, and the passkey when it was approved, with no content and no amount; when the entry can't be written, the step doesn't happen.