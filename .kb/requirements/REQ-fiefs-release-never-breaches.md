---
title: Releasing a reservation or its unfilled part never raises a fief's usage or its exit-fee reserve, so a cancel never breaches the lease
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-13
  - proposal:P-25
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:31:22.896Z'
semantic_text: Releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was, never raises the exit-fee reserve the fief holds, and raises no breach, so a cancel never breaches the lease; a sale's unspent exit-fee reserve goes back to the holding while the fief still holds units of it and is released when it holds none; breaches are judged on fills alone.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: def3968da53d78a729d5f8304c2803d5f75a26456c31a62311ddb6045c39f7e3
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
  - claim_key: CLAIM-4A855223BF544CB1
    claim_text: a sale's unspent exit-fee reserve goes back to the holding while the fief still holds units of it and is released when it holds none
    role: normative
    status: ontology_gap
    span:
      start: 234
      end: 366
    subjects:
      - fiefs.release_usage
  - claim_key: CLAIM-04823B4D1CDB9892
    claim_text: breaches are judged on fills alone
    role: descriptive
    status: missing
    span:
      start: 368
      end: 402
    subjects:
      - fiefs.release_usage
logic_claims:
  - CLAIM-C632FEE7A5E9CD17
  - CLAIM-4A855223BF544CB1
  - CLAIM-04823B4D1CDB9892
rationale: Reason not stated
id: REQ-fiefs-release-never-breaches
type: req
---
Releasing a reservation, or what a confirmed cancel left unfilled of it, only ever lowers the usage or leaves it as it was, never raises the exit-fee reserve the fief holds, and raises no breach, so a cancel never breaches the lease; a sale's unspent exit-fee reserve goes back to the holding while the fief still holds units of it and is released when it holds none; breaches are judged on fills alone.

## Context

Reason not stated

## Source

> Releases never breach. Keep TestReleasesNeverRaiseUsage and extend it to the exit reserve.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.
