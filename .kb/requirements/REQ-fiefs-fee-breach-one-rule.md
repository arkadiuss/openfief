---
title: 'A fill''''''''s fee past its reservation breaches by one rule for buys and sales: past_fee_schedule beyond the fee schedule''''''''s fee, past_reservation within it'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
semantic_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: a fee beyond the fee schedule''s fee for the fill raises past_fee_schedule, a reconciliation mismatch, whatever the fill''s reservation held for it; the part of what the fill took past its reservation, judged on the fill''s net effect, that isn''t beyond the schedule''s fee raises past_reservation, a lease breach and a bug signal; each is raised at most once, and neither without such a part; when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker''s fee, and what even its whole fee does not account for raises past_reservation besides.'
semantic_inventory:
  - claim_key: CLAIM-643BD2A4D870ECCB
    claim_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: a fee beyond the fee schedule''s fee for the fill raises past_fee_schedule, a reconciliation mismatch, whatever the fill''s reservation held for it'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 208
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-7E32267075F585A3
    claim_text: the part of what the fill took past its reservation, judged on the fill's net effect, that isn't beyond the schedule's fee raises past_reservation, a lease breach and a bug signal
    role: descriptive
    status: missing
    span:
      start: 210
      end: 389
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-49144FCD5C8A0DB5
    claim_text: each is raised at most once, and neither without such a part
    role: descriptive
    status: missing
    span:
      start: 391
      end: 451
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-F2386D0391E2E889
    claim_text: when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides
    role: condition
    status: ontology_gap
    span:
      start: 453
      end: 773
    subjects:
      - fiefs.fee_breach_split
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3932039f8c98de833bda1f27ac4766a0c915e948ed3320c020041b14cdbba6a0
logic_claims:
  - CLAIM-643BD2A4D870ECCB
  - CLAIM-7E32267075F585A3
  - CLAIM-49144FCD5C8A0DB5
  - CLAIM-F2386D0391E2E889
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:15.590Z'
rationale: One rule explains every fee breach. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged.
id: REQ-fiefs-fee-breach-one-rule
type: req
---
A fill's fee breaches by one rule, a buy's and a sale's alike: a fee beyond the fee schedule's fee for the fill raises past_fee_schedule, a reconciliation mismatch, whatever the fill's reservation held for it; the part of what the fill took past its reservation, judged on the fill's net effect, that isn't beyond the schedule's fee raises past_reservation, a lease breach and a bug signal; each is raised at most once, and neither without such a part; when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides.

## Source

> Buy-side fee overruns, split like sells. The part of a fee beyond the schedule's fee for that fill is past_fee_schedule (reconciliation_mismatch). The part within the schedule but beyond the reservation stays past_reservation; that's a bug signal. One rule explains every fee breach. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

## Context

One rule explains every fee breach. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged.