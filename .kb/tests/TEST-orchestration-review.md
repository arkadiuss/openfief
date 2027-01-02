---
title: A review is within its limits or says which part is not
status: active
sourceFile: internal/orchestration/review_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T16:49:26.000Z'
id: TEST-orchestration-review
type: test
---
Table tests of Review.Check: each limit of each text and list, control characters, invalid UTF-8, a change without a source and an instrument named twice, each refused with a public text that names the part; and of Review.Same.