---
title: Two kinds hang and a third goes on
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T08:10:50.159Z'
id: SCEN-identity-approval-call-per-kind
type: scenario
---
Given three kinds of approval and room for four calls, when the takers of two kinds hang, then approvals of the third are still taken and its ends let go of, and the core's log has an error that names each kind that has no room left. However many kinds are configured, the core's pool has a call for each; with a pool too small for that, the core doesn't start.