---
title: A fief has one wake at a time over any number of replicas, recorded with its cause before anything starts and ended as done, failed or timed out
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: A fief has one wake at a time over any number of replicas, recorded with its cause before anything starts and ended as done, failed or timed out; one caller only starts it; one that is overdue is stopped before it is ended, and stays open while it can't be stopped; one that never started is asked for again; the events of one that isn't done go with the next wake; each of its states is written to the audit log in the transaction that stores it.
rationale: Two wakes of one agent at once would act twice on the same picture, and a crash must not leave a fief asleep for good.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:45:11.072Z'
semantic_inventory:
  - claim_key: CLAIM-ABD377F3B6E4F497
    claim_text: A fief has one wake at a time over any number of replicas, recorded with its cause before anything starts and ended as done, failed or timed out
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 144
    subjects:
      - orchestration.one_wake
  - claim_key: CLAIM-23824237529C1AC8
    claim_text: one caller only starts it
    role: descriptive
    status: missing
    span:
      start: 146
      end: 171
    subjects:
      - orchestration.one_wake
  - claim_key: CLAIM-4219AB68AB4FDE9A
    claim_text: one that is overdue is stopped before it is ended
    role: normative
    status: ontology_gap
    span:
      start: 173
      end: 222
    subjects:
      - orchestration.one_wake
  - claim_key: CLAIM-C7283DDF60169410
    claim_text: stays open while it can't be stopped
    role: normative
    status: missing
    span:
      start: 228
      end: 264
    subjects:
      - orchestration.one_wake
  - claim_key: CLAIM-28931E6DFDB05737
    claim_text: one that never started is asked for again
    role: descriptive
    status: missing
    span:
      start: 266
      end: 307
    subjects:
      - orchestration.one_wake
  - claim_key: CLAIM-B30751CB791D5264
    claim_text: the events of one that isn't done go with the next wake
    role: descriptive
    status: missing
    span:
      start: 309
      end: 364
    subjects:
      - orchestration.one_wake
  - claim_key: CLAIM-E81CE8A1B4118DE4
    claim_text: each of its states is written to the audit log in the transaction that stores it
    role: descriptive
    status: missing
    span:
      start: 366
      end: 446
    subjects:
      - orchestration.one_wake
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f3087705bb537d3b2b5c45c8c6c99f9b2ef27e4246dbb96cae2060c2100ee022
logic_claims:
  - CLAIM-ABD377F3B6E4F497
  - CLAIM-23824237529C1AC8
  - CLAIM-4219AB68AB4FDE9A
  - CLAIM-C7283DDF60169410
  - CLAIM-28931E6DFDB05737
  - CLAIM-B30751CB791D5264
  - CLAIM-E81CE8A1B4118DE4
id: REQ-orchestration-one-wake
type: req
---
A fief has one wake at a time over any number of replicas, recorded with its cause before anything starts and ended as done, failed or timed out; one caller only starts it; one that is overdue is stopped before it is ended, and stays open while it can't be stopped; one that never started is asked for again; the events of one that isn't done go with the next wake; each of its states is written to the audit log in the transaction that stores it.

## Context

Two wakes of one agent at once would act twice on the same picture, and a crash must not leave a fief asleep for good.

## Source

Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24.