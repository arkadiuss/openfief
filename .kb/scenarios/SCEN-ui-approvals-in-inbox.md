---
title: A request waits and nothing else does
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:11.159Z'
id: SCEN-ui-approvals-in-inbox
type: scenario
---
Given no open attention item and one approval request that waits, when the owner opens the Inbox, then the navigation counts one, the Inbox links to the request's list and doesn't say that nothing needs them, and the navigation still has four places.