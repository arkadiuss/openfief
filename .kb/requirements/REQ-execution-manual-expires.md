---
title: An intent to place by hand ends as the session after its own opens
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-306
semantic_text: In manual mode an intent the owner hasn't marked placed ends when the session after its own opens, never while that can't be told, and one the owner has marked placed doesn't expire.
rationale: The owner needs time to mark an order they placed late in the day, and a marked one has an order at the institution.
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:52.467Z'
semantic_inventory:
  - claim_key: CLAIM-7F91D4F339D3A9A4
    claim_text: In manual mode an intent the owner hasn't marked placed ends when the session after its own opens, never while that can't be told, and one the owner has marked placed doesn't expire
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 181
    subjects:
      - execution.manual_intent_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ae7ddaa954308f8f25dfd7a6f18c56d7feb41418f4a8141a8ab86ae227d9170b
logic_claims:
  - CLAIM-7F91D4F339D3A9A4
id: REQ-execution-manual-expires
type: req
---
In manual mode an intent the owner hasn't marked placed ends when the session after its own opens, never while that can't be told, and one the owner has marked placed doesn't expire.

## Context

The owner needs time to mark an order they placed late in the day, and a marked one has an order at the institution.

## Source

> In manual mode an intent the owner hasn't marked placed ends only when the session after that one opens, so there is time to mark an order placed late in the day. One the owner has marked placed doesn't expire, since its order is at the institution: it waits for its import (D-291).

docs/DESIGN.md, D-306.