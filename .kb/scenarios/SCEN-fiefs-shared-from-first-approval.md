---
title: A fief joins its account's grant when it is first approved, and stays
status: active
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T15:29:42.302Z'
id: SCEN-fiefs-shared-from-first-approval
type: scenario
---
Given a viewer granted an account, when a fief on it is only proposed, or was refused, withdrawn or expired before any approval, then only the owner sees it. When the owner has approved it, then the viewer sees its numbers, also after a kill or a removed passkey sent it back to proposed.