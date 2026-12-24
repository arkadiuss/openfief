---
title: An approval written by hand makes no change
status: active
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T19:47:56.671Z'
id: SCEN-identity-approval-entered-before-use
type: scenario
---
Given a row of the table inserted as approved, then the database refuses it. Given an open request moved to approved with a signature that verifies, but not by the owner's step, so that the audit log has no entry of it, when the consumer uses it, then it is refused and nothing changes.