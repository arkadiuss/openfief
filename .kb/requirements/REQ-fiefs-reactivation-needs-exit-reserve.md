---
title: A suspended fief is reactivated only from settled books, every order confirmed done and no reservation open, and once every holding has its exit-fee reserve, restored in the step from what is available or an approved top-up
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-12
  - proposal:P-13
  - proposal:P-24
semantic_text: Reactivating a suspended fief is refused, as the hand-over of a revoked fief's holdings is, until every one of the fief's orders is confirmed done, cancelled, filled or reconciled, and while any reservation is open; once its books are settled, it is refused while any holding lacks its exit-fee reserve, as it does once a sale spent more of the reserve it claimed on fees than its sold units' share while some of its units stay unsold, unless the same step restores the reserve from what is available or brings a top-up the owner approved, from which it is restored; each holding's exit-fee reserve shortfall is exposed for the reactivation screen; nothing tops up or restores the reserve without the owner's approval in that step.
semantic_inventory:
  - claim_key: CLAIM-D3D765DB515C5817
    claim_text: Reactivating a suspended fief is refused, as the hand-over of a revoked fief's holdings is, until every one of the fief's orders is confirmed done, cancelled, filled or reconciled, and while any reservation is open
    role: descriptive
    status: missing
    span:
      start: 0
      end: 214
    subjects:
      - fiefs.reactivation_exit_reserve
  - claim_key: CLAIM-3719B97B06BD18BB
    claim_text: once its books are settled, it is refused while any holding lacks its exit-fee reserve, as it does once a sale spent more of the reserve it claimed on fees than its sold units' share while some of its units stay unsold, unless the same step restores the reserve from what is available or brings a top-up the owner approved, from which it is restored
    role: exception
    status: ontology_gap
    span:
      start: 216
      end: 565
    subjects:
      - fiefs.reactivation_exit_reserve
  - claim_key: CLAIM-757660AE4B630D18
    claim_text: each holding's exit-fee reserve shortfall is exposed for the reactivation screen
    role: descriptive
    status: missing
    span:
      start: 567
      end: 647
    subjects:
      - fiefs.reactivation_exit_reserve
  - claim_key: CLAIM-13B356B503C51AD3
    claim_text: nothing tops up or restores the reserve without the owner's approval in that step
    role: descriptive
    status: missing
    span:
      start: 649
      end: 730
    subjects:
      - fiefs.reactivation_exit_reserve
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f4e6173516525b37d6c1ec55270f465f3f48876408c8009d9e6dfb13b9bcb3f9
logic_claims:
  - CLAIM-D3D765DB515C5817
  - CLAIM-3719B97B06BD18BB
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
Reactivating a suspended fief is refused, as the hand-over of a revoked fief's holdings is, until every one of the fief's orders is confirmed done, cancelled, filled or reconciled, and while any reservation is open; once its books are settled, it is refused while any holding lacks its exit-fee reserve, as it does once a sale spent more of the reserve it claimed on fees than its sold units' share while some of its units stay unsold, unless the same step restores the reserve from what is available or brings a top-up the owner approved, from which it is restored; each holding's exit-fee reserve shortfall is exposed for the reactivation screen; nothing tops up or restores the reserve without the owner's approval in that step.

## Source

> Reactivating a fief is refused while any holding lacks its exit reserve, unless that step restores the reserve from what's available, or the owner approves a top-up (P-12) in the same step. Expose the gap: a function returning per-holding exit-reserve shortfalls, for the reactivation screen. There's no silent top-up anywhere.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

> Gate reactivation the way hand-over is gated. Every order is confirmed done (cancelled, filled or reconciled) and no reservation is open. Pass the orders the same way HandOver takes them. Then delete RestoreExitReserve's path for an in-flight sale rather than specify it.
>
> A top-up in ReapproveWith restores first, and anything above the shortfall stays in the sleeve.

Design session rulings on the reactivation gate, 2026-12-23, as the coordinator session relayed them, pending the author's decision.

## Context

Reason not stated
