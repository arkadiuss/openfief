---
title: A kill voids the approvals in its scope
status: active
origin:
  kind: agent
  ref: Decisions D-275 and D-277, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T22:02:09.328Z'
id: SCEN-identity-approval-kill-voids
type: scenario
---
Given requests open, or approved and not used, when a kill names their subjects in its transaction, then they end and can't be approved or used; and when the owner finishes one at the same moment, then either its change was made first or it is refused, never both a kill and a change after it.