---
title: A sale reserves its units and only what its estimated fee is more than its units' exit-fee reserve, refused for an extra order whose fee does not fit
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
semantic_text: A sale reserves the units it sells, so two sales never sell the same units, claims its units' pro rata share of the holding's exit-fee reserve, rounded up to the currency's smallest unit and never more than the reserve, and reserves of the lease only what its estimated fee, the larger of the fee the agent expects and the fee schedule's fee for its units at its limit, is more than that share, with nothing offset by its expected proceeds; a sale that is not the holding's complete exit is refused when it reserves if that does not fit what is available, and the complete exit is never refused for its fee.
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:31:01.804Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 12f239c03a2ac91ee512a7d1ad3427c08003f8adf0fee83d62f60074e7232436
semantic_inventory:
  - claim_key: CLAIM-CA5DDD5A57B78ACB
    claim_text: A sale reserves the units it sells, so two sales never sell the same units, claims its units' pro rata share of the holding's exit-fee reserve, rounded up to the currency's smallest unit and never more than the reserve, and reserves of the lease only what its estimated fee, the larger of the fee the agent expects and the fee schedule's fee for its units at its limit, is more than that share, with nothing offset by its expected proceeds
    role: descriptive
    status: missing
    span:
      start: 0
      end: 439
    subjects:
      - fiefs.sale_reservation
  - claim_key: CLAIM-03A03B7CBF08344B
    claim_text: a sale that is not the holding's complete exit is refused when it reserves if that does not fit what is available, and the complete exit is never refused for its fee
    role: normative
    status: ontology_gap
    span:
      start: 441
      end: 606
    subjects:
      - fiefs.sale_reservation
logic_claims:
  - CLAIM-CA5DDD5A57B78ACB
  - CLAIM-03A03B7CBF08344B
id: REQ-fiefs-sale-reserves-units
type: req
rationale: Reason not stated
---
A sale reserves the units it sells, so two sales never sell the same units, claims its units' pro rata share of the holding's exit-fee reserve, rounded up to the currency's smallest unit and never more than the reserve, and reserves of the lease only what its estimated fee, the larger of the fee the agent expects and the fee schedule's fee for its units at its limit, is more than that share, with nothing offset by its expected proceeds; a sale that is not the holding's complete exit is refused when it reserves if that does not fit what is available, and the complete exit is never refused for its fee.

## Context

Reason not stated

## Source

> A sell reserves only what its estimated fee exceeds the exit reserve for those units. Remove the max(0, fee - units x limit) offset.
>
> Each extra order's fee beyond the exit reserve must fit what is available, or the reservation is refused. One complete exit per holding is always guaranteed.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.