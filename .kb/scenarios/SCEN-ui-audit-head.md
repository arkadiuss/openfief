---
title: The owner reads the audit chain's head on the Audit log page
status: active
origin:
  kind: agent
  ref: Proposal P-83 in docs/proposals/ (commit 1801253c, not decided), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:45:32.438Z'
id: SCEN-ui-audit-head
type: scenario
---
Given an owner's session and a log with entries, when the owner opens the Audit log page, with any filter or on any page, then it shows the number and hash of the newest entry of the whole log, in one piece to copy, in the form core audit verify --expect-head takes. Given an empty log, then it shows none.