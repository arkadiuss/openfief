---
title: Releasing a reservation or its unfilled part never raises a fief's usage or its exit-fee reserve, so a cancel never breaches the lease
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
origin:
  kind: agent
  ref: Design session rulings on seven edge cases of proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T05:19:25.235Z'
semantic_text: Releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was, never raises the exit-fee reserve the fief holds, and raises no breach, so a cancel never breaches the lease; a sale's unspent exit-fee reserve goes back to the holding whole when the sale leaves units of it unsold, and is released when the sale sold all its units or the fief holds none; breaches are judged on fills alone.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ba12637d7077093f74efad30d5d77518096331cf3183883032b3a31ffe07c8fe
semantic_inventory:
  - claim_key: CLAIM-C632FEE7A5E9CD17
    claim_text: Releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was, never raises the exit-fee reserve the fief holds, and raises no breach, so a cancel never breaches the lease
    role: descriptive
    status: missing
    span:
      start: 0
      end: 232
    subjects:
      - fiefs.release_usage
  - claim_key: CLAIM-6E5915D909120934
    claim_text: a sale's unspent exit-fee reserve goes back to the holding whole when the sale leaves units of it unsold, and is released when the sale sold all its units or the fief holds none
    role: normative
    status: ontology_gap
    span:
      start: 234
      end: 411
    subjects:
      - fiefs.release_usage
  - claim_key: CLAIM-04823B4D1CDB9892
    claim_text: breaches are judged on fills alone
    role: descriptive
    status: missing
    span:
      start: 413
      end: 447
    subjects:
      - fiefs.release_usage
logic_claims:
  - CLAIM-C632FEE7A5E9CD17
  - CLAIM-6E5915D909120934
  - CLAIM-04823B4D1CDB9892
rationale: Reason not stated
id: REQ-fiefs-release-never-breaches
type: req
---
Releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was, never raises the exit-fee reserve the fief holds, and raises no breach, so a cancel never breaches the lease; a sale's unspent exit-fee reserve goes back to the holding whole when the sale leaves units of it unsold, and is released when the sale sold all its units or the fief holds none; breaches are judged on fills alone.

## Source

> No change: the unspent exit reserve still returns to the holding whole on a cancel after partial fills.

Design session rulings on seven edge cases, 2026-12-23, as the coordinator session relayed them.

Earlier, from the design session's ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23:

> Releases never breach. Keep TestReleasesNeverRaiseUsage and extend it to the exit reserve.

## Context

Reason not stated
