---
title: A buy reserves the exit fee of the units it buys, held per holding until they are sold, so a fief never reaches its whole lease without its exit covered
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-13
semantic_text: A buy reserves, besides its notional and its own fee, the fee schedule's fee for selling the units it buys at its limit; as the buy fills, that exit-fee reserve moves to the holding and stays in the fief's usage while the fief holds the units; a sale claims its units' pro rata share, which pays the sale's fee first and is released as the units are sold; every share is rounded down once to 8 decimal places with the remainder left exactly in the holding, so the exit-fee reserve never leaks or goes negative, and a fief whose usage reaches its lease still has its exit covered.
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:30:59.349Z'
semantic_inventory:
  - claim_key: CLAIM-F7E69199FF332882
    claim_text: A buy reserves, besides its notional and its own fee, the fee schedule's fee for selling the units it buys at its limit
    role: descriptive
    status: missing
    span:
      start: 0
      end: 119
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-3CAD448F062B1646
    claim_text: as the buy fills, that exit-fee reserve moves to the holding and stays in the fief's usage while the fief holds the units
    role: descriptive
    status: missing
    span:
      start: 121
      end: 242
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-62751E2B586E935B
    claim_text: a sale claims its units' pro rata share, which pays the sale's fee first and is released as the units are sold
    role: descriptive
    status: missing
    span:
      start: 244
      end: 354
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-ED397BD16BC0778D
    claim_text: every share is rounded down once to 8 decimal places with the remainder left exactly in the holding, so the exit-fee reserve never leaks or goes negative, and a fief whose usage reaches its lease still has its exit covered
    role: descriptive
    status: missing
    span:
      start: 356
      end: 578
    subjects:
      - fiefs.round_trip_reserve
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8bd87d5786345f56c59309854b9ecb2e956ab0c8862709f134f419275099e1f5
logic_claims:
  - CLAIM-F7E69199FF332882
  - CLAIM-3CAD448F062B1646
  - CLAIM-62751E2B586E935B
  - CLAIM-ED397BD16BC0778D
rationale: Reason not stated
id: REQ-fiefs-round-trip-reserve
type: req
---
A buy reserves, besides its notional and its own fee, the fee schedule's fee for selling the units it buys at its limit; as the buy fills, that exit-fee reserve moves to the holding and stays in the fief's usage while the fief holds the units; a sale claims its units' pro rata share, which pays the sale's fee first and is released as the units are sold; every share is rounded down once to 8 decimal places with the remainder left exactly in the holding, so the exit-fee reserve never leaks or goes negative, and a fief whose usage reaches its lease still has its exit covered.

## Context

Reason not stated

## Source

> A buy reserves its own fee plus the estimated exit fee, from a fee schedule. The exit-fee reserve stays in usage while the fief holds the units, held per holding, released pro rata as units are sold, rounded once at stated places and mode with an exact remainder, so it never leaks or goes negative.
>
> At fill, a sale's fee is paid from the exit reserve first, then from the sell's own reservation.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.
