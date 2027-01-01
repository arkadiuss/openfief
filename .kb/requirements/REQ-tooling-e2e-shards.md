---
title: Every end-to-end test runs in a shard on both clusters
status: open
firmness: exploratory
tags:
  - tooling
  - ci
semantic_text: Every test of the end-to-end suite must run in a shard that CI runs on both k3d and kind, and a shard's proof receipts must go only to tests that the shard ran.
rationale: The suite is split into shards so that CI is faster; a split must not drop a test from a cluster or record a receipt for a test that did not run.
origin:
  kind: agent
  ref: docs/dev/pipeline.md, the e2e job
  recorded_at: '2027-01-01T22:09:11.000Z'
semantic_inventory:
  - claim_key: CLAIM-5C835EECB0F472D0
    claim_text: Every test of the end-to-end suite must run in a shard that CI runs on both k3d and kind, and a shard's proof receipts must go only to tests that the shard ran
    role: normative
    status: missing
    span:
      start: 0
      end: 159
    subjects:
      - end-to-end shard
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 12f02a60ee02da56fb01a899ff5c466cfb103bbc5c1916e6362df3f2bdd7a1e5
logic_claims:
  - CLAIM-5C835EECB0F472D0
id: REQ-tooling-e2e-shards
type: req
---
Every test of the end-to-end suite must run in a shard that CI runs on both k3d and kind, and a shard's proof receipts must go only to tests that the shard ran.

## Context

The suite is split into shards so that CI is faster; a split must not drop a test from a cluster or record a receipt for a test that did not run.

## Source

docs/dev/pipeline.md, the e2e job.