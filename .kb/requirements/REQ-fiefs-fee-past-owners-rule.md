---
title: A fee the owner's fee rule doesn't explain is booked, suspends nothing and raises an item that asks the owner to check the rule
status: open
firmness: default
tags:
  - control-plane
  - decision:D-291
  - decision:D-247
  - decision:D-236
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T10:43:42.083Z'
rationale: The owner placed the order themselves and set the rule, so a fee above it most likely means that the rule is off.
semantic_text: On an account without a trading connection, a fill whose fee the owner's fee rule doesn't explain, or whose fee takes it past its reservation while the rule can't be read, is booked with that fee and raises past_fee_rule; past_fee_rule suspends nothing, whatever the size of the fee, also when the fee takes the usage past the lease; the later parts of an order whose fees used up its reservation don't suspend the fief either; while the usage is past the lease nothing is available for a buy; an attention item, one for each order, tells the owner to check the account's fee rule; a fill priced past its limit, or of more units than its order had left, suspends the fief there as on any account.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 732e4b8e8fb685d803bf255e3a2307b316e5aca067312903dd840c88c7622068
semantic_inventory:
  - claim_key: CLAIM-85935FC2F73228BF
    claim_text: On an account without a trading connection, a fill whose fee the owner's fee rule doesn't explain, or whose fee takes it past its reservation while the rule can't be read, is booked with that fee and raises past_fee_rule
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 220
    subjects:
      - fiefs.fee_past_owners_rule
  - claim_key: CLAIM-833FB4AC8872C98D
    claim_text: past_fee_rule suspends nothing, whatever the size of the fee, also when the fee takes the usage past the lease
    role: normative
    status: ontology_gap
    span:
      start: 222
      end: 332
    subjects:
      - fiefs.fee_past_owners_rule
  - claim_key: CLAIM-D50C2CE0E813AC83
    claim_text: the later parts of an order whose fees used up its reservation don't suspend the fief either
    role: descriptive
    status: missing
    span:
      start: 334
      end: 426
    subjects:
      - fiefs.fee_past_owners_rule
  - claim_key: CLAIM-B6ED5ABB91626B6D
    claim_text: while the usage is past the lease nothing is available for a buy
    role: descriptive
    status: missing
    span:
      start: 428
      end: 492
    subjects:
      - fiefs.fee_past_owners_rule
  - claim_key: CLAIM-2700773F17152AF0
    claim_text: an attention item, one for each order, tells the owner to check the account's fee rule
    role: descriptive
    status: missing
    span:
      start: 494
      end: 580
    subjects:
      - fiefs.fee_past_owners_rule
  - claim_key: CLAIM-5A51A9F4BCB99A15
    claim_text: a fill priced past its limit, or of more units than its order had left, suspends the fief there as on any account
    role: descriptive
    status: missing
    span:
      start: 582
      end: 695
    subjects:
      - fiefs.fee_past_owners_rule
logic_claims:
  - CLAIM-85935FC2F73228BF
  - CLAIM-833FB4AC8872C98D
  - CLAIM-D50C2CE0E813AC83
  - CLAIM-B6ED5ABB91626B6D
  - CLAIM-2700773F17152AF0
  - CLAIM-5A51A9F4BCB99A15
id: REQ-fiefs-fee-past-owners-rule
type: req
---
On an account without a trading connection, a fill whose fee the owner's fee rule doesn't explain, or whose fee takes it past its reservation while the rule can't be read, is booked with that fee and raises past_fee_rule; past_fee_rule suspends nothing, whatever the size of the fee, also when the fee takes the usage past the lease; the later parts of an order whose fees used up its reservation don't suspend the fief either; while the usage is past the lease nothing is available for a buy; an attention item, one for each order, tells the owner to check the account's fee rule; a fill priced past its limit, or of more units than its order had left, suspends the fief there as on any account.

## Context

On a connected account the same fee stays past_fee_schedule, which suspends the fief (REQ-fiefs-fee-breach-one-rule).

## Source

D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-30 on fees past the owner's fee rule, as the coordinator session relayed them.