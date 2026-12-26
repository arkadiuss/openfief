---
title: 'A fill''''''''s fee past its reservation breaches by one rule for buys and sales: past_fee_schedule beyond the fee schedule''''''''s fee, past_reservation within it'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
semantic_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: what the fees of its order up to this fill come to beyond the larger of the fee schedule''s fee for the whole order at its limit price, or for a sale at a fill''s price when that is higher, and the sum of the schedule''s fees for the fills so far, each rounded up to the currency''s smallest unit, raises past_fee_schedule, a reconciliation mismatch, once for each charge and whatever the fill''s reservation held for it; the part of what the fill took past its reservation, judged on the fill''s net effect, that the schedule explains raises past_reservation, a lease breach and a bug signal; each is raised at most once, and neither without such a part; when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker''s fee, and what even its whole fee does not account for raises past_reservation besides; and once an order is settled its fees are judged once more, against the units that filled: what the schedule does not explain raises past_fee_schedule, unless a fill of the order raised it before, and a schedule that can''t be read then raises nothing.'
semantic_inventory:
  - claim_key: CLAIM-3B69140C54B76EB6
    claim_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: what the fees of its order up to this fill come to beyond the larger of the fee schedule''s fee for the whole order at its limit price, or for a sale at a fill''s price when that is higher, and the sum of the schedule''s fees for the fills so far, each rounded up to the currency''s smallest unit, raises past_fee_schedule, a reconciliation mismatch, once for each charge and whatever the fill''s reservation held for it'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 478
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-65022FCE46C3519D
    claim_text: the part of what the fill took past its reservation, judged on the fill's net effect, that the schedule explains raises past_reservation, a lease breach and a bug signal
    role: descriptive
    status: missing
    span:
      start: 480
      end: 649
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-49144FCD5C8A0DB5
    claim_text: each is raised at most once, and neither without such a part
    role: descriptive
    status: missing
    span:
      start: 651
      end: 711
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-F2386D0391E2E889
    claim_text: when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides
    role: condition
    status: ontology_gap
    span:
      start: 713
      end: 1033
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-C2C9AD9C41203132
    claim_text: 'and once an order is settled its fees are judged once more, against the units that filled: what the schedule does not explain raises past_fee_schedule, unless a fill of the order raised it before'
    role: exception
    status: ontology_gap
    span:
      start: 1035
      end: 1230
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-6592C00F569EDD75
    claim_text: a schedule that can't be read then raises nothing
    role: normative
    status: missing
    span:
      start: 1236
      end: 1285
    subjects:
      - fiefs.fee_breach_split
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 71815fc3ef22c1b05f6ac40ba095511669dc36974c73ad1f829a0f74e53836d6
logic_claims:
  - CLAIM-3B69140C54B76EB6
  - CLAIM-65022FCE46C3519D
  - CLAIM-49144FCD5C8A0DB5
  - CLAIM-F2386D0391E2E889
  - CLAIM-C2C9AD9C41203132
  - CLAIM-6592C00F569EDD75
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:15.590Z'
rationale: One rule explains every fee breach. A broker may charge the whole order's fee with the first fill, or a fee with each, and none of these is an overcharge. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged. Settling judges once more since the fee of a whole order explains a fill's until its rest is cancelled; a short outage of the schedule then must not suspend every fief with an order that ends in it.
id: REQ-fiefs-fee-breach-one-rule
type: req
---
A fill's fee breaches by one rule, a buy's and a sale's alike: what the fees of its order up to this fill come to beyond the larger of the fee schedule's fee for the whole order at its limit price, or for a sale at a fill's price when that is higher, and the sum of the schedule's fees for the fills so far, each rounded up to the currency's smallest unit, raises past_fee_schedule, a reconciliation mismatch, once for each charge and whatever the fill's reservation held for it; the part of what the fill took past its reservation, judged on the fill's net effect, that the schedule explains raises past_reservation, a lease breach and a bug signal; each is raised at most once, and neither without such a part; when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides; and once an order is settled its fees are judged once more, against the units that filled: what the schedule does not explain raises past_fee_schedule, unless a fill of the order raised it before, and a schedule that can't be read then raises nothing.

## Source

> Buy-side fee overruns, split like sells. The part of a fee beyond the schedule's fee for that fill is past_fee_schedule (reconciliation_mismatch). The part within the schedule but beyond the reservation stays past_reservation; that's a bug signal. One rule explains every fee breach. A broker may charge the whole order's fee with the first fill, or a fee with each, and none of these is an overcharge. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged. Settling judges once more since the fee of a whole order explains a fill's until its rest is cancelled; a short outage of the schedule then must not suspend every fief with an order that ends in it.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

## Context

One rule explains every fee breach. A broker may charge the whole order's fee with the first fill, or a fee with each, and none of these is an overcharge. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged. Settling judges once more since the fee of a whole order explains a fill's until its rest is cancelled; a short outage of the schedule then must not suspend every fief with an order that ends in it.