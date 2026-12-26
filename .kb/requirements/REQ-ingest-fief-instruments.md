---
title: What fiefs may trade is priced by the connectors that may know it
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The core must ask a market-data connector that may be told what fiefs may trade, and no other, for the closes of the instruments on the latest lists of the approved, active and suspended fiefs, and of those in each request to approve a new fief that still waits for the owner; it must not ask for those of a proposed fief that no such request is about, of a closed or a revoked one, or of a list whose approval was voided, and a request that can't be read must not keep the others from it.
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:31:11.464Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 147f1b533241287e138f917b5d88b865329e5ba70f64fefe355bf5f1d3e25947
semantic_inventory:
  - claim_key: CLAIM-DB7047E74A176519
    claim_text: The core must ask a market-data connector that may be told what fiefs may trade, and no other, for the closes of the instruments on the latest lists of the approved, active and suspended fiefs, and of those in each request to approve a new fief that still waits for the owner
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 275
    subjects:
      - ingest.fief_instrument_requests
  - claim_key: CLAIM-5E1325F24E82BFD1
    claim_text: it must not ask for those of a proposed fief that no such request is about, of a closed or a revoked one, or of a list whose approval was voided
    role: normative
    status: missing
    span:
      start: 277
      end: 421
    subjects:
      - ingest.fief_instrument_requests
  - claim_key: CLAIM-338257C265E88708
    claim_text: a request that can't be read must not keep the others from it
    role: normative
    status: missing
    span:
      start: 427
      end: 488
    subjects:
      - ingest.fief_instrument_requests
logic_claims:
  - CLAIM-DB7047E74A176519
  - CLAIM-5E1325F24E82BFD1
  - CLAIM-338257C265E88708
id: REQ-ingest-fief-instruments
type: req
---
The core must ask a market-data connector that may be told what fiefs may trade, and no other, for the closes of the instruments on the latest lists of the approved, active and suspended fiefs, and of those in each request to approve a new fief that still waits for the owner; it must not ask for those of a proposed fief that no such request is about, of a closed or a revoked one, or of a list whose approval was voided, and a request that can't be read must not keep the others from it.

## Context

D-93 also has them asked for while a request to approve the fief is open. Such a request doesn't carry the list yet, so that part is missing. An open change request's added instruments stay out. This requirement is exploratory, for the author to confirm or change.

## Source

D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25