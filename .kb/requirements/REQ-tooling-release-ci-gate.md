---
title: A release starts only from a green commit
status: open
firmness: exploratory
tags:
  - release
  - ci
semantic_text: A release that publishes must start only from a commit whose CI run on main finished green, and must stop when there is no such run or it can't be read.
rationale: A release ships the images and bundle of the commit it starts from, so what CI tested is what is released; a check that passes when it cannot read the answer protects nothing.
origin:
  kind: agent
  ref: docs/dev/pipeline.md, Releases
  recorded_at: '2027-01-01T23:11:18.000Z'
semantic_inventory:
  - claim_key: CLAIM-8190FCB661EF477C
    claim_text: A release that publishes must start only from a commit whose CI run on main finished green
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 90
    subjects:
      - release gate
  - claim_key: CLAIM-66F08C070939D5CE
    claim_text: must stop when there is no such run or it can't be read
    role: normative
    status: missing
    span:
      start: 96
      end: 151
    subjects:
      - release gate
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 96d944b3fca20750efac1da1021ab07b9f130178683f08365fd96245d4b40a61
logic_claims:
  - CLAIM-8190FCB661EF477C
  - CLAIM-66F08C070939D5CE
id: REQ-tooling-release-ci-gate
type: req
---
A release that publishes must start only from a commit whose CI run on main finished green, and must stop when there is no such run or it can't be read.

## Context

A release ships the images and bundle of the commit it starts from, so what CI tested is what is released; a check that passes when it cannot read the answer protects nothing.

## Source

docs/dev/pipeline.md, Releases.