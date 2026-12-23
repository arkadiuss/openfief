---
title: The rules are checked as the owner approves
status: active
origin:
  kind: agent
  ref: Proposals P-85 and P-86, docs/proposals/control-plane.md (commit 40fc4243, not decided), with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:18:42.630Z'
id: SCEN-identity-approval-rules-checked-again
type: scenario
---
Given an open request, when the owner signs it and a rule now denies, then the request ends as refused with the rule's ID, neither approved nor denied by the owner; when a rule can't be checked, or the consumer fails, then nothing the consumer wrote stays, the request stays open, the signature is never accepted again, and the owner approves with a new one; when the rules allow it, then it is approved, used and the change made in one transaction.