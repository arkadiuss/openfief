---
title: What fiefs may trade is priced by the connectors that may know it
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The core must ask a market-data connector that may be told what fiefs may trade, and no other, for the closes of the instruments on the latest lists of the approved, active and suspended fiefs; it must not ask for a proposed, closed or revoked fief's, nor for a list whose approval was voided.
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:31:11.464Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: aaeed3c0005a8a7a0841115eec2a9a8268cb2da5ad82d664bb1ebb984b601ab5
semantic_inventory:
  - claim_key: CLAIM-95D2B87942EAD959
    claim_text: The core must ask a market-data connector that may be told what fiefs may trade, and no other, for the closes of the instruments on the latest lists of the approved, active and suspended fiefs
    role: normative
    status: missing
    span:
      start: 0
      end: 192
    subjects:
      - ingest.fief_instrument_requests
  - claim_key: CLAIM-D419332668A2A2A7
    claim_text: it must not ask for a proposed, closed or revoked fief's, nor for a list whose approval was voided
    role: normative
    status: missing
    span:
      start: 194
      end: 292
    subjects:
      - ingest.fief_instrument_requests
logic_claims:
  - CLAIM-95D2B87942EAD959
  - CLAIM-D419332668A2A2A7
id: REQ-ingest-fief-instruments
type: req
---
The core must ask a market-data connector that may be told what fiefs may trade, and no other, for the closes of the instruments on the latest lists of the approved, active and suspended fiefs; it must not ask for a proposed, closed or revoked fief's, nor for a list whose approval was voided.

## Context

D-93 also has them asked for while a request to approve the fief is open. Such a request doesn't carry the list yet, so that part is missing. An open change request's added instruments stay out. This requirement is exploratory, for the author to confirm or change.

## Source

D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25