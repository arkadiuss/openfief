---
title: A broker's long ID is kept by its hash
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-290
semantic_text: The gateway keeps an ID that the broker chose for an order, an execution or a confirmation as it is up to 128 bytes, and a longer one by its SHA-256, wherever it reads it.
rationale: An approval names such IDs, and what is signed has a limit. A longer one that is cut could become the same as another, and a fill is booked once under its ID.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T14:13:34.186Z'
semantic_inventory:
  - claim_key: CLAIM-B1672183C2E2625D
    claim_text: The gateway keeps an ID that the broker chose for an order, an execution or a confirmation as it is up to 128 bytes, and a longer one by its SHA-256, wherever it reads it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 170
    subjects:
      - execution.broker_ids
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 02add281fb248e91ed101b31bbe3f0aacfddd3b5209ef4b6e5117fb01f52bc36
logic_claims:
  - CLAIM-B1672183C2E2625D
id: REQ-execution-broker-ids-bounded
type: req
---
The gateway keeps an ID that the broker chose for an order, an execution or a confirmation as it is up to 128 bytes, and a longer one by its SHA-256, wherever it reads it.

## Context

An approval names such IDs, and what is signed has a limit. A longer one that is cut could become the same as another, and a fill is booked once under its ID.

## Source

> **[D-290]** A fill is keyed by that ID, wherever it arrives from

docs/DESIGN.md, D-290; the bound is from the coordinator session's brief, 2026-12-25.