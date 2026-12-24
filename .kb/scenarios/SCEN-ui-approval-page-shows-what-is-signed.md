---
title: The owner reads a request and approves it
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:17.657Z'
id: SCEN-ui-approval-page-shows-what-is-signed
type: scenario
---
Given a request that waits, when the owner opens it, then the page shows its words, its exact text, its hash and what approving does above the button; and when the page shows something else than what waits, then the core refuses to begin the signature.