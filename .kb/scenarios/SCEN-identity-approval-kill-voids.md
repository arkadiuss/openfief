---
title: A kill voids the approvals in its scope
status: active
origin:
  kind: agent
  ref: Proposals P-85 and P-86, docs/proposals/control-plane.md (commit 40fc4243, not decided), with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:18:43.854Z'
id: SCEN-identity-approval-kill-voids
type: scenario
---
Given requests open, or approved and not used, when a kill names their subjects in its transaction, then they end and can't be approved or used; and when the owner finishes one at the same moment, then either its change was made first or it is refused, never both a kill and a change after it.