---
title: What is the owner's answer, path by path
status: active
sourceFile: cmd/core/ownersanswer_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-260, row "Approval decided", with the coordinator session's brief on what counts as the owner's answer, 2027-01-02
  recorded_at: '2027-01-02T02:12:39.000Z'
id: TEST-execution-owners-answer
type: test
---
On a disposable PostgreSQL, each path that publishes or ends an intent says on the event whether it is the owner's answer, and a denial on the approval page wakes the agent once.