---
title: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-248
  - decision:D-249
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:15.655Z'
semantic_text: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes; one that no fief can take is kept apart once, with what booking it to its account needs, and its caller is told; one that unreadable rows of its fief, intent or order stand in the way of is kept once and booked once they are repaired, the oldest first; one reported for another account, for an unknown intent or for an order that cannot be its intent's is kept once with that reason; one whose fee is negative or in another currency than its price, or that has no time, is kept once with that reason; a kept fill suspends its active fief unless the fief is over or the intent unknown; one whose execution ID another order of its account has is kept once with that reason, unless it names the broker's order that has it, and is then a repeat.
rationale: A fill is always booked, keyed by the broker's execution ID, one for a fief that is over belongs to its account and an unexplained difference suspends the fief (D-247), and a cancel's confirmation can cross it (D-249). How a rebate or a foreign fee counts against the lease isn't decided.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b3641af0903dc003b0173ed77b617a92f8c44f5af112cd7611bc3b6f1499c65
semantic_inventory:
  - claim_key: CLAIM-520B46D134FD894A
    claim_text: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes
    role: descriptive
    status: missing
    span:
      start: 0
      end: 143
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-F876429F5E27070D
    claim_text: one that no fief can take is kept apart once, with what booking it to its account needs, and its caller is told
    role: descriptive
    status: missing
    span:
      start: 145
      end: 256
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-399B196557257479
    claim_text: one that unreadable rows of its fief, intent or order stand in the way of is kept once and booked once they are repaired, the oldest first
    role: descriptive
    status: missing
    span:
      start: 258
      end: 396
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-06747044E193121B
    claim_text: one reported for another account, for an unknown intent or for an order that cannot be its intent's is kept once with that reason
    role: normative
    status: ontology_gap
    span:
      start: 398
      end: 527
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-2A50F7B0CA2B0360
    claim_text: one whose fee is negative or in another currency than its price, or that has no time, is kept once with that reason
    role: descriptive
    status: missing
    span:
      start: 529
      end: 644
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-845FE9607CF65271
    claim_text: a kept fill suspends its active fief unless the fief is over or the intent unknown
    role: exception
    status: ontology_gap
    span:
      start: 646
      end: 728
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-4C59EB55199B9F12
    claim_text: one whose execution ID another order of its account has is kept once with that reason, unless it names the broker's order that has it, and is then a repeat
    role: exception
    status: ontology_gap
    span:
      start: 730
      end: 885
    subjects:
      - execution.fill_booking_transaction
logic_claims:
  - CLAIM-520B46D134FD894A
  - CLAIM-F876429F5E27070D
  - CLAIM-399B196557257479
  - CLAIM-06747044E193121B
  - CLAIM-2A50F7B0CA2B0360
  - CLAIM-845FE9607CF65271
  - CLAIM-4C59EB55199B9F12
id: REQ-execution-fill-booked-in-one-transaction
type: req
---
A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes; one that no fief can take is kept apart once, with what booking it to its account needs, and its caller is told; one that unreadable rows of its fief, intent or order stand in the way of is kept once and booked once they are repaired, the oldest first; one reported for another account, for an unknown intent or for an order that cannot be its intent's is kept once with that reason; one whose fee is negative or in another currency than its price, or that has no time, is kept once with that reason; a kept fill suspends its active fief unless the fief is over or the intent unknown; one whose execution ID another order of its account has is kept once with that reason, unless it names the broker's order that has it, and is then a repeat.

## Context

A fill is always booked, keyed by the broker's execution ID, one for a fief that is over belongs to its account and an unexplained difference suspends the fief (D-247), and a cancel's confirmation can cross it (D-249). How a rebate or a foreign fee counts against the lease isn't decided. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24.