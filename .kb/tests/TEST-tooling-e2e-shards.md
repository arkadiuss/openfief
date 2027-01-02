---
title: Every end-to-end test runs in a shard that CI runs on both clusters
status: active
sourceFile: test/e2e/shardcheck/shardcheck_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/dev/pipeline.md, the e2e job
  recorded_at: '2027-01-01T22:09:11.000Z'
id: TEST-tooling-e2e-shards
type: test
---
Reads the Taskfile's e2e:<shard> tasks, the tests of test/e2e, the CI workflow, kibi's proof integrations and the end-to-end test records, and fails when a test is in no shard's -run or -skip selection, when the e2e matrix isn't those shards on k3d and kind, when a shard has no proof integration running its task, or when a record's integration runs a task that doesn't run the record's tests.