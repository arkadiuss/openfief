---
title: The page that revokes a fief says what becomes of each kind of open order
status: open
firmness: exploratory
tags:
  - control-plane
  - ui
  - decision:D-239
  - decision:D-271
origin:
  kind: agent
  ref: Author decisions D-239 and D-271 in section 4 of docs/DESIGN.md, with the sentences the author approved for the page that revokes as the coordinator session relayed them, 2026-12-31
  recorded_at: '2026-12-31T11:48:02.941Z'
rationale: A revocation can't be undone, so the owner has to know that a sale of their own can still sell after it.
semantic_text: The page that revokes a fief says that the agent's open orders are cancelled only while one is open; it says that a sale the owner ordered goes on after the revocation only while one is open; a revocation leaves the owner's sale open at the broker; the page of the revoked fief lists that sale with the way to cancel it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2d19294a2e27bfab851da5dfde3cd29c230a25acf0ff4aa3366fe82b0cbb8107
semantic_inventory:
  - claim_key: CLAIM-824E2E59FD0ADD0A
    claim_text: The page that revokes a fief says that the agent's open orders are cancelled only while one is open
    role: descriptive
    status: missing
    span:
      start: 0
      end: 99
    subjects:
      - ui.revocation_orders
  - claim_key: CLAIM-153E9D002E58C4B2
    claim_text: it says that a sale the owner ordered goes on after the revocation only while one is open
    role: descriptive
    status: missing
    span:
      start: 101
      end: 190
    subjects:
      - ui.revocation_orders
  - claim_key: CLAIM-EA278B00197497A6
    claim_text: a revocation leaves the owner's sale open at the broker
    role: descriptive
    status: missing
    span:
      start: 192
      end: 247
    subjects:
      - ui.revocation_orders
  - claim_key: CLAIM-B45DDD150A0F7599
    claim_text: the page of the revoked fief lists that sale with the way to cancel it
    role: descriptive
    status: missing
    span:
      start: 249
      end: 319
    subjects:
      - ui.revocation_orders
logic_claims:
  - CLAIM-824E2E59FD0ADD0A
  - CLAIM-153E9D002E58C4B2
  - CLAIM-EA278B00197497A6
  - CLAIM-B45DDD150A0F7599
id: REQ-ui-revoke-names-each-order
type: req
---
The page that revokes a fief says that the agent's open orders are cancelled only while one is open; it says that a sale the owner ordered goes on after the revocation only while one is open; a revocation leaves the owner's sale open at the broker; the page of the revoked fief lists that sale with the way to cancel it.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-239 and D-271 in section 4 of docs/DESIGN.md, with the sentences the author approved for the page that revokes as the coordinator session relayed them, 2026-12-31.