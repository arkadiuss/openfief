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
  recorded_at: '2026-12-24T10:59:56.038Z'
semantic_text: The gateway trades a fief on the account stored with it; a manual fief on an account without a trading connection has no broker to be compared with; any other fief whose account is missing from the trading connections takes no new intent and sends no agent's order until the account is there again; an order that was never tried ends at its withdrawal, its expiry or a kill also while the account is missing; an order the broker may have keeps its reservation, and its cancel is asked for until the account is back.
rationale: The owner signed the account (D-285), so the gateway asks nothing else which it is, and a missing connection must not pass for an account traded by hand.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f3af382ba064affeea05391e25ff4efe9e9cc0c29582c607b3ac518bb68ab847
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
  - claim_key: CLAIM-65E11DD929DA129A
    claim_text: any other fief whose account is missing from the trading connections takes no new intent and sends no agent's order until the account is there again
    role: descriptive
    status: missing
    span:
      start: 149
      end: 297
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-563A1589B809A3D3
    claim_text: an order that was never tried ends at its withdrawal, its expiry or a kill also while the account is missing
    role: descriptive
    status: missing
    span:
      start: 299
      end: 407
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-8B39EB1B4AD27A7D
    claim_text: an order the broker may have keeps its reservation, and its cancel is asked for until the account is back
    role: descriptive
    status: missing
    span:
      start: 409
      end: 514
    subjects:
      - execution.stored_account
logic_claims:
  - CLAIM-A17520852CB6707F
  - CLAIM-D4B59E74BFBDE42C
  - CLAIM-65E11DD929DA129A
  - CLAIM-563A1589B809A3D3
  - CLAIM-8B39EB1B4AD27A7D
id: REQ-execution-gateway-stored-account
type: req
---
The gateway trades a fief on the account stored with it; a manual fief on an account without a trading connection has no broker to be compared with; any other fief whose account is missing from the trading connections takes no new intent and sends no agent's order until the account is there again; an order that was never tried ends at its withdrawal, its expiry or a kill also while the account is missing; an order the broker may have keeps its reservation, and its cancel is asked for until the account is back.

## Context

The owner signed the account (D-285), so the gateway asks nothing else which it is, and a missing connection must not pass for an account traded by hand. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.