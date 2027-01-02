---
title: The SDK writes a review and hands the last one to the next wake
status: active
sourceFile: sdk/go/openfief/agenttest/agenttest_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T21:02:16.000Z'
id: TEST-sdk-go-agent-review
type: test
---
TestAWakeHasOneReview: over the stand-in core, a wake writes its review, the same again succeeds, another one already exists, and the next wake is handed the one kept.