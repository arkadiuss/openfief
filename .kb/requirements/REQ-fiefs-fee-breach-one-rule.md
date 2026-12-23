---
title: 'A fill''''''''s fee past its reservation breaches by one rule for buys and sales: past_fee_schedule beyond the fee schedule''''''''s fee, past_reservation within it'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
semantic_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: the part of what the fill took past what its reservation held for it, judged on the fill''s net effect, that its fee has beyond the fee schedule''s fee for the fill raises past_fee_schedule, a reconciliation mismatch; the part within the schedule''s fee but beyond the reservation raises past_reservation, a lease breach and a bug signal; each is raised at most once, and neither without such a part; when the fee schedule fails, the part the fill''s fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker''s fee, and what even its whole fee does not account for raises past_reservation besides.'
semantic_inventory:
  - claim_key: CLAIM-CE74493E9E510A86
    claim_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: the part of what the fill took past what its reservation held for it, judged on the fill''s net effect, that its fee has beyond the fee schedule''s fee for the fill raises past_fee_schedule, a reconciliation mismatch'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 277
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-98C7F72EB9110170
    claim_text: the part within the schedule's fee but beyond the reservation raises past_reservation, a lease breach and a bug signal
    role: descriptive
    status: missing
    span:
      start: 279
      end: 397
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-49144FCD5C8A0DB5
    claim_text: each is raised at most once, and neither without such a part
    role: descriptive
    status: missing
    span:
      start: 399
      end: 459
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-37563651A4E54B54
    claim_text: when the fee schedule fails, the part the fill's fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides
    role: condition
    status: missing
    span:
      start: 461
      end: 713
    subjects:
      - fiefs.fee_breach_split
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f406387fe46ad49020c2cb888272bdf2a3af3a827363c0392fa9173940ebf77b
logic_claims:
  - CLAIM-CE74493E9E510A86
  - CLAIM-98C7F72EB9110170
  - CLAIM-49144FCD5C8A0DB5
  - CLAIM-37563651A4E54B54
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:15.590Z'
rationale: One rule explains every fee breach.
id: REQ-fiefs-fee-breach-one-rule
type: req
---
A fill's fee breaches by one rule, a buy's and a sale's alike: the part of what the fill took past what its reservation held for it, judged on the fill's net effect, that its fee has beyond the fee schedule's fee for the fill raises past_fee_schedule, a reconciliation mismatch; the part within the schedule's fee but beyond the reservation raises past_reservation, a lease breach and a bug signal; each is raised at most once, and neither without such a part; when the fee schedule fails, the part the fill's fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides.

## Source

> Buy-side fee overruns, split like sells. The part of a fee beyond the schedule's fee for that fill is past_fee_schedule (reconciliation_mismatch). The part within the schedule but beyond the reservation stays past_reservation; that's a bug signal. One rule explains every fee breach.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

## Context

One rule explains every fee breach.