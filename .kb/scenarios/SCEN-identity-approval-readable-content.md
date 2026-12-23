---
title: Content that hides or reorders characters is refused
status: active
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T19:47:55.941Z'
id: SCEN-identity-approval-readable-content
type: scenario
---
Given a content with a control character other than a newline or a tab, a bidirectional override, a zero-width character or another that shows as nothing, when a request for it is made, then it is refused; a content with a newline, a tab, or letters of any script is accepted.