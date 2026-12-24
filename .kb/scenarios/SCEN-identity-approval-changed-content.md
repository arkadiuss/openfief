---
title: A new request for the same subject ends the pending one
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:40:55.764Z'
id: SCEN-identity-approval-changed-content
type: scenario
---
Given a request for a subject, open or approved and not used, when the consumer asks again for the same subject and kind, then the earlier one is superseded and can't be approved or used, and the later one waits for the owner; a request's content never changes in place. When it asks for exactly what is open, then nothing is stored and it gets the open request.