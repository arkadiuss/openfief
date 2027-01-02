---
title: A test is added that no shard selects
status: active
origin:
  kind: agent
  ref: docs/dev/pipeline.md, the e2e job
  recorded_at: '2027-01-01T22:09:11.000Z'
id: SCEN-tooling-e2e-shards
type: scenario
---
Given an end-to-end test that no e2e:<shard> task selects, when task test runs, then it fails and names the test.