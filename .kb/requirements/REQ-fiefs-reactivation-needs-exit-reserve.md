---
title: A suspended fief is reactivated only once every holding has its exit-fee reserve, restored in the step from what is available or an approved top-up
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-12
  - proposal:P-13
  - proposal:P-24
semantic_text: Reactivating a suspended fief is refused while any holding lacks its exit-fee reserve, as it does once a sale spent more of the reserve it claimed on fees than its sold units' share while some of its units stay unsold, unless the same step restores the reserve from what is available or brings a top-up the owner approved, from which it is restored; each holding's exit-fee reserve shortfall is exposed for the reactivation screen; nothing tops up or restores the reserve without the owner's approval in that step.
semantic_inventory:
  - claim_key: CLAIM-0C0D19050B267230
    claim_text: Reactivating a suspended fief is refused while any holding lacks its exit-fee reserve, as it does once a sale spent more of the reserve it claimed on fees than its sold units' share while some of its units stay unsold, unless the same step restores the reserve from what is available or brings a top-up the owner approved, from which it is restored
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 348
    subjects:
      - fiefs.reactivation_exit_reserve
  - claim_key: CLAIM-757660AE4B630D18
    claim_text: each holding's exit-fee reserve shortfall is exposed for the reactivation screen
    role: descriptive
    status: missing
    span:
      start: 350
      end: 430
    subjects:
      - fiefs.reactivation_exit_reserve
  - claim_key: CLAIM-13B356B503C51AD3
    claim_text: nothing tops up or restores the reserve without the owner's approval in that step
    role: descriptive
    status: missing
    span:
      start: 432
      end: 513
    subjects:
      - fiefs.reactivation_exit_reserve
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4c1c808381359c0227cc809d144f0b4a3a5f69b12ef5fcb0beea6803aeaf3407
logic_claims:
  - CLAIM-0C0D19050B267230
  - CLAIM-757660AE4B630D18
  - CLAIM-13B356B503C51AD3
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:20.334Z'
rationale: Reason not stated
id: REQ-fiefs-reactivation-needs-exit-reserve
type: req
---
Reactivating a suspended fief is refused while any holding lacks its exit-fee reserve, as it does once a sale spent more of the reserve it claimed on fees than its sold units' share while some of its units stay unsold, unless the same step restores the reserve from what is available or brings a top-up the owner approved, from which it is restored; each holding's exit-fee reserve shortfall is exposed for the reactivation screen; nothing tops up or restores the reserve without the owner's approval in that step.

## Source

> Reactivating a fief is refused while any holding lacks its exit reserve, unless that step restores the reserve from what's available, or the owner approves a top-up (P-12) in the same step. Expose the gap: a function returning per-holding exit-reserve shortfalls, for the reactivation screen. There's no silent top-up anywhere.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

## Context

Reason not stated
