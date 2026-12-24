---
title: The gateway trades a fief on the account stored with it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
  - decision:D-269
  - decision:D-283
  - decision:D-285
  - decision:D-287
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T12:12:55.344Z'
semantic_text: The gateway trades a fief on the account stored with it; a manual fief on an account without a trading connection has no broker to be compared with; any other fief whose account is missing from the trading connections takes no new intent; no order is attempted while its account has no trading connection, the owner's own sale included, whatever the fief's mode is by then; an order that was never tried ends at its withdrawal, its expiry or a kill, and a sale when the owner cancels it, also while the account is missing; an order the broker may have keeps its reservation, and its cancel is asked for until the account is back.
rationale: The owner signed the account (D-285), so the gateway asks nothing else which it is, and a missing connection must not pass for an account traded by hand.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c39cfe4eb9e807d4bfc18e4695c21005db1532c69a324e35aef5239c197be2f6
semantic_inventory:
  - claim_key: CLAIM-A17520852CB6707F
    claim_text: The gateway trades a fief on the account stored with it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 55
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-D4B59E74BFBDE42C
    claim_text: a manual fief on an account without a trading connection has no broker to be compared with
    role: descriptive
    status: missing
    span:
      start: 57
      end: 147
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-1BF95E5677875DAF
    claim_text: any other fief whose account is missing from the trading connections takes no new intent
    role: descriptive
    status: missing
    span:
      start: 149
      end: 237
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-88F13FE4AD644243
    claim_text: no order is attempted while its account has no trading connection, the owner's own sale included, whatever the fief's mode is by then
    role: descriptive
    status: missing
    span:
      start: 239
      end: 372
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-8CB7A528B22AA61E
    claim_text: an order that was never tried ends at its withdrawal, its expiry or a kill, and a sale when the owner cancels it, also while the account is missing
    role: normative
    status: ontology_gap
    span:
      start: 374
      end: 521
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-8B39EB1B4AD27A7D
    claim_text: an order the broker may have keeps its reservation, and its cancel is asked for until the account is back
    role: descriptive
    status: missing
    span:
      start: 523
      end: 628
    subjects:
      - execution.stored_account
logic_claims:
  - CLAIM-A17520852CB6707F
  - CLAIM-D4B59E74BFBDE42C
  - CLAIM-1BF95E5677875DAF
  - CLAIM-88F13FE4AD644243
  - CLAIM-8CB7A528B22AA61E
  - CLAIM-8B39EB1B4AD27A7D
id: REQ-execution-gateway-stored-account
type: req
---
The gateway trades a fief on the account stored with it; a manual fief on an account without a trading connection has no broker to be compared with; any other fief whose account is missing from the trading connections takes no new intent; no order is attempted while its account has no trading connection, the owner's own sale included, whatever the fief's mode is by then; an order that was never tried ends at its withdrawal, its expiry or a kill, and a sale when the owner cancels it, also while the account is missing; an order the broker may have keeps its reservation, and its cancel is asked for until the account is back.

## Context

The owner signed the account (D-285), so the gateway asks nothing else which it is, and a missing connection must not pass for an account traded by hand. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.