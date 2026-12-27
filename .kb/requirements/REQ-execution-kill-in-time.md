---
title: A kill's cancels are sent within five seconds, whatever holds the database
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-245
  - decision:D-248
  - decision:D-275
origin:
  kind: agent
  ref: Author decisions D-233, D-248 and D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on kills with a full pool, 2026-12-26
  recorded_at: '2026-12-27T00:17:44.948Z'
semantic_text: The cancels of all that is open at the broker when the core has the signed kill are sent within five seconds, also while the core's database connections are all taken, a fief is locked or the passkey's use can't be stored; an order that reaches the broker while the kill still stops the fiefs is cancelled in the next sweep; the intents that no order was sent for come last and are gone on with by the gateway's runs; the kill's answer waits only a limited time for the database and tells what it doesn't know as unknown.
rationale: A busy database is likely just when the owner kills, and an order that stays open meanwhile can still be filled.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a56a43ee394a1a35b600136148b7d90f0cc4cb844ae6178ed54b59efb63fd98d
semantic_inventory:
  - claim_key: CLAIM-851BBFE97DC8487D
    claim_text: The cancels of all that is open at the broker when the core has the signed kill are sent within five seconds, also while the core's database connections are all taken, a fief is locked or the passkey's use can't be stored
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 221
    subjects:
      - execution.kill_in_time
  - claim_key: CLAIM-E2A293875F99F8D8
    claim_text: an order that reaches the broker while the kill still stops the fiefs is cancelled in the next sweep
    role: descriptive
    status: missing
    span:
      start: 223
      end: 323
    subjects:
      - execution.kill_in_time
  - claim_key: CLAIM-FB6A41B70CD63604
    claim_text: the intents that no order was sent for come last and are gone on with by the gateway's runs
    role: descriptive
    status: missing
    span:
      start: 325
      end: 416
    subjects:
      - execution.kill_in_time
  - claim_key: CLAIM-843856B103EDEF5B
    claim_text: the kill's answer waits only a limited time for the database and tells what it doesn't know as unknown
    role: descriptive
    status: missing
    span:
      start: 418
      end: 520
    subjects:
      - execution.kill_in_time
logic_claims:
  - CLAIM-851BBFE97DC8487D
  - CLAIM-E2A293875F99F8D8
  - CLAIM-FB6A41B70CD63604
  - CLAIM-843856B103EDEF5B
id: REQ-execution-kill-in-time
type: req
---
The cancels of all that is open at the broker when the core has the signed kill are sent within five seconds, also while the core's database connections are all taken, a fief is locked or the passkey's use can't be stored; an order that reaches the broker while the kill still stops the fiefs is cancelled in the next sweep; the intents that no order was sent for come last and are gone on with by the gateway's runs; the kill's answer waits only a limited time for the database and tells what it doesn't know as unknown.

## Context

A busy database is likely just when the owner kills, and an order that stays open meanwhile can still be filled. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-248 and D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on kills with a full pool, 2026-12-26.