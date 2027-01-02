---
title: End-to-end shard
status: active
fact_kind: subject
subject_key: end-to-end shard
origin:
  kind: agent
  ref: docs/dev/pipeline.md, the e2e job
  recorded_at: '2027-01-01T22:16:53.000Z'
id: FACT-tooling-e2e-shard
type: fact
---
A part of the end-to-end suite that runs on a cluster of its own, with its own install: a Taskfile task e2e:<shard> that selects its tests, and a proof integration that runs that task. It is not a CI job, of which each shard has one per cluster, and not a go test run, of which a shard may have more than one.