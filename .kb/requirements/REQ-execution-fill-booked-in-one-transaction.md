---
title: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T18:21:00.912Z'
semantic_text: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes; one that no fief can take is kept apart once, with what booking it to its account needs, and its caller is told; one that unreadable rows of its fief, intent or order stand in the way of is kept once and booked once they are repaired, the oldest first; one reported for another account, for an unknown intent or for an order that cannot be its intent's is kept once with that reason; one booked to another order of its account is refused.
rationale: A fill is always booked, keyed by the broker's execution ID, and one for a fief that is over belongs to its account (D-247), and a cancel's confirmation can cross it (D-249).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2eed567affa2366fed12e054eaba85228d4f9b422a4a322a0f3b4b0f2f857859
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
  - claim_key: CLAIM-0B0D59FA7E5B4997
    claim_text: one booked to another order of its account is refused
    role: descriptive
    status: missing
    span:
      start: 529
      end: 582
    subjects:
      - execution.fill_booking_transaction
logic_claims:
  - CLAIM-520B46D134FD894A
  - CLAIM-F876429F5E27070D
  - CLAIM-399B196557257479
  - CLAIM-06747044E193121B
  - CLAIM-0B0D59FA7E5B4997
id: REQ-execution-fill-booked-in-one-transaction
type: req
---
A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time and whenever it comes; one that no fief can take is kept apart once, with what booking it to its account needs, and its caller is told; one that unreadable rows of its fief, intent or order stand in the way of is kept once and booked once they are repaired, the oldest first; one reported for another account, for an unknown intent or for an order that cannot be its intent's is kept once with that reason; one booked to another order of its account is refused.

## Context

A fill is always booked, keyed by the broker's execution ID, and one for a fief that is over belongs to its account (D-247), and a cancel's confirmation can cross it (D-249). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.