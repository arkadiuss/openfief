---
title: Releasing a reservation or its unfilled part never raises a fief's usage, so a cancel never breaches the lease
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-25
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:48.395Z'
semantic_text: A sale's paid fee counts in full as reserved usage from the fill that paid it, so moving it to the shortfall when its reservation is released leaves the usage unchanged; releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was and raises no breach, so a cancel never breaches the lease; breaches are judged on fills alone.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2da47360671b745120bab20ba0c4aee2f389e8cc21968e7dfcd1d8402621055d
semantic_inventory:
  - claim_key: CLAIM-0204F51436DF339A
    claim_text: A sale's paid fee counts in full as reserved usage from the fill that paid it, so moving it to the shortfall when its reservation is released leaves the usage unchanged
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 168
    subjects:
      - fiefs.release_usage
  - claim_key: CLAIM-59195108DA035E65
    claim_text: releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was and raises no breach, so a cancel never breaches the lease
    role: descriptive
    status: missing
    span:
      start: 170
      end: 351
    subjects:
      - fiefs.release_usage
  - claim_key: CLAIM-04823B4D1CDB9892
    claim_text: breaches are judged on fills alone
    role: descriptive
    status: missing
    span:
      start: 353
      end: 387
    subjects:
      - fiefs.release_usage
logic_claims:
  - CLAIM-0204F51436DF339A
  - CLAIM-59195108DA035E65
  - CLAIM-04823B4D1CDB9892
rationale: Reason not stated
id: REQ-fiefs-release-never-breaches
type: req
---
A sale's paid fee counts in full as reserved usage from the fill that paid it, so moving it to the shortfall when its reservation is released leaves the usage unchanged; releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was and raises no breach, so a cancel never breaches the lease; breaches are judged on fills alone.

## Context

Reason not stated

## Source

> A cancel must never breach. A sale's fee was reserved (P-13), so a paid fee moving from reserved to the shortfall leaves usage unchanged, and Release/ReleaseUnfilled only ever lower usage. No exemption: remove any breach path from Release/ReleaseUnfilled. Breaches are judged on fills alone.

Design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23, as the coordinator session relayed them.
