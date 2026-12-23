---
title: A changed content is a new request
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:42.675Z'
id: SCEN-identity-approval-changed-content
type: scenario
---
Given a request for a subject, open or approved and not used, when the consumer asks again for the same subject and kind, then the earlier one is superseded and can't be approved or used, and the later one waits for the owner; a request's content never changes in place.