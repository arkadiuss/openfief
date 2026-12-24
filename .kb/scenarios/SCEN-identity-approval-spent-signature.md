---
title: What the log says of a signature given for nothing
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:41:00.959Z'
id: SCEN-identity-approval-spent-signature
type: scenario
---
Given an open request the owner signs. When a rule denies, the log has the owner's spent signature with its passkey and the rule's refusal. When the connection breaks as the approval commits and it was kept, the owner is told it is approved and the log does not say that it wasn't taken.