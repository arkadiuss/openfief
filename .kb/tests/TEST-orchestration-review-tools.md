---
title: A review is checked after the caller is
status: active
sourceFile: internal/orchestration/app/agenttools/tools_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:28:07.000Z'
id: TEST-orchestration-review-tools
type: test
---
TestWriteReview: another agent is refused before anything of the review is looked at, none is malformed, one over a limit is refused, an allowed one is stored with the thesis version and handed to the next GetWake.