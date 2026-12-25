---
title: Limits compare only within one currency
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: The limits of orders that nobody booked are compared only with those in the same currency.
rationale: The higher number isn't the dearer unit across currencies, so the cash of the other currency would look missing.
origin:
  kind: agent
  ref: Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24
  recorded_at: '2026-12-24T21:37:21.111Z'
semantic_inventory:
  - claim_key: CLAIM-517FD0A509D8C262
    claim_text: The limits of orders that nobody booked are compared only with those in the same currency
    role: descriptive
    status: missing
    span:
      start: 0
      end: 89
    subjects:
      - execution.limits_in_one_currency
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b6eb6374c8285a5ee22ac1c1b20eca361ac7668bf67e6e2481010fc2988c605
logic_claims:
  - CLAIM-517FD0A509D8C262
id: REQ-execution-one-currency
type: req
---
The limits of orders that nobody booked are compared only with those in the same currency.

## Context

The higher number isn't the dearer unit across currencies, so the cash of the other currency would look missing.

## Source



Decisions D-247 and D-281 in section 4 of docs/DESIGN.md, and Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24