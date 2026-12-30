---
title: 'A fill''s fee past its reservation breaches by one rule for buys and sales: past_fee_schedule beyond the fee schedule''s fee, fee_past_reservation within it, up to the order''s fees'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
semantic_text: 'A fill''s fee breaches by one rule, a buy''s and a sale''s alike: what the fees of its order up to this fill come to beyond the larger of the fee schedule''s fee for the whole order at its limit price, or for a sale at a fill''s price when that is higher, and the sum of the schedule''s fees for the fills so far, each rounded up to the currency''s smallest unit, raises past_fee_schedule, a reconciliation mismatch, once for each charge and whatever the fill''s reservation held for it; the part of what the fill took past its reservation, judged on the fill''s net effect, that the schedule explains raises fee_past_reservation, which suspends nothing, when the fill''s units were reserved, a buy''s cost is within its limit and that part is no more than the order''s fees so far that the schedule explains, and past_reservation, a lease breach, otherwise; each is raised at most once, and neither without such a part; when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker''s fee, and what even its whole fee does not account for raises past_reservation besides; and once an order is settled its fees are judged once more, against the units that filled: what the schedule does not explain raises past_fee_schedule, unless a fill of the order raised it before, and a schedule that can''t be read then raises nothing; and where the schedule is the rule the owner set on the account, past_fee_rule stands for both past_fee_schedule and fee_not_checked, and past_reservation is raised only for more than all that the order''s fees came to, explained or not.'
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
  - claim_key: CLAIM-4B6EBBC6127F015D
    claim_text: the part of what the fill took past its reservation, judged on the fill's net effect, that the schedule explains raises fee_past_reservation, which suspends nothing, when the fill's units were reserved, a buy's cost is within its limit and that part is no more than the order's fees so far that the schedule explains, and past_reservation, a lease breach, otherwise
    role: normative
    status: ontology_gap
    span:
      start: 480
      end: 845
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-49144FCD5C8A0DB5
    claim_text: each is raised at most once, and neither without such a part
    role: descriptive
    status: missing
    span:
      start: 847
      end: 907
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-F2386D0391E2E889
    claim_text: when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides
    role: condition
    status: ontology_gap
    span:
      start: 909
      end: 1229
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-C2C9AD9C41203132
    claim_text: 'and once an order is settled its fees are judged once more, against the units that filled: what the schedule does not explain raises past_fee_schedule, unless a fill of the order raised it before'
    role: exception
    status: ontology_gap
    span:
      start: 1231
      end: 1426
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-6592C00F569EDD75
    claim_text: a schedule that can't be read then raises nothing
    role: normative
    status: missing
    span:
      start: 1432
      end: 1481
    subjects:
      - fiefs.fee_breach_split
  - claim_key: CLAIM-9E3AFBC71B930FEB
    claim_text: and where the schedule is the rule the owner set on the account, past_fee_rule stands for both past_fee_schedule and fee_not_checked, and past_reservation is raised only for more than all that the order's fees came to, explained or not
    role: descriptive
    status: missing
    span:
      start: 1483
      end: 1718
    subjects:
      - fiefs.fee_breach_split
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e137cad62fee08d85f4a2c05f5f492874366b7a23a496b00460092d9e86e4e82
logic_claims:
  - CLAIM-3B69140C54B76EB6
  - CLAIM-4B6EBBC6127F015D
  - CLAIM-49144FCD5C8A0DB5
  - CLAIM-F2386D0391E2E889
  - CLAIM-C2C9AD9C41203132
  - CLAIM-6592C00F569EDD75
  - CLAIM-9E3AFBC71B930FEB
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:15:54.455Z'
rationale: One rule explains every fee breach. A broker may charge the whole order's fee with the first fill, or a fee with each, and none of these is an overcharge. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged. A reservation holds one fee, so a minimum on each part, or each part's fee rounded up, passes it with nobody at fault; the bound keeps anything else from passing as a fee. Settling judges once more since the fee of a whole order explains a fill's until its rest is cancelled; a short outage of the schedule then must not suspend every fief with an order that ends in it.
id: REQ-fiefs-fee-breach-one-rule
type: req
---
A fill's fee breaches by one rule, a buy's and a sale's alike: what the fees of its order up to this fill come to beyond the larger of the fee schedule's fee for the whole order at its limit price, or for a sale at a fill's price when that is higher, and the sum of the schedule's fees for the fills so far, each rounded up to the currency's smallest unit, raises past_fee_schedule, a reconciliation mismatch, once for each charge and whatever the fill's reservation held for it; the part of what the fill took past its reservation, judged on the fill's net effect, that the schedule explains raises fee_past_reservation, which suspends nothing, when the fill's units were reserved, a buy's cost is within its limit and that part is no more than the order's fees so far that the schedule explains, and past_reservation, a lease breach, otherwise; each is raised at most once, and neither without such a part; when the fee schedule fails, a fill within its reservation raises nothing, and of what one took past it the part its fee could account for raises fee_not_checked instead, a reconciliation mismatch, the fill is booked with the broker's fee, and what even its whole fee does not account for raises past_reservation besides; and once an order is settled its fees are judged once more, against the units that filled: what the schedule does not explain raises past_fee_schedule, unless a fill of the order raised it before, and a schedule that can't be read then raises nothing; and where the schedule is the rule the owner set on the account, past_fee_rule stands for both past_fee_schedule and fee_not_checked, and past_reservation is raised only for more than all that the order's fees came to, explained or not.

## Context

One rule explains every fee breach. A broker may charge the whole order's fee with the first fill, or a fee with each, and none of these is an overcharge. The agent names the fee it expects, so judging a fee against the reservation alone would let a large estimate hide what the broker charged. A reservation holds one fee, so a minimum on each part, or each part's fee rounded up, passes it with nobody at fault; the bound keeps anything else from passing as a fee. Settling judges once more since the fee of a whole order explains a fill's until its rest is cancelled; a short outage of the schedule then must not suspend every fief with an order that ends in it.

## Source

> A fill that passes its reservation by its fee alone, as when a broker charges its minimum fee on each part of an order, doesn't suspend the fief where the fee schedule explains the fee of each part: it is booked, and an attention item (D-130) tells the owner.
>
> "Suspends nothing" is for the overrun by explained fees alone. Say in the code where the bound is (the overrun is no more than the order's explained fees), and test one grosz above it: that suspends.

D-247, docs/DESIGN.md; the coordinator session's rulings on the plan for it, 2026-12-26. And D-291 with the sentences of 2026-12-27 in D-247 and D-236.