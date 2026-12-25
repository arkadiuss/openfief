---
title: A market-data connector's watermark goes only to the plugin it came from
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: Before a sync calls a market-data connector, the core must empty the watermark kept for its instance when the grant no longer approves marketData or fiefInstruments that it approved when the instance last synced, or when the running image comes from another repository or a signer known to be another; an updated image from the same repository and signer must keep it, and so must an instance that no plugin runs for.
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-3 to P-6, 2026-12-25
  recorded_at: '2026-12-25T22:08:39.629Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fcd38636c78eb07dffd35d7e7ab3cd01ddfadde35bfb23dab58131f1a65799dd
semantic_inventory:
  - claim_key: CLAIM-0B58EDAFAB90B95E
    claim_text: Before a sync calls a market-data connector, the core must empty the watermark kept for its instance when the grant no longer approves marketData or fiefInstruments that it approved when the instance last synced, or when the running image comes from another repository or a signer known to be another
    role: normative
    status: missing
    span:
      start: 0
      end: 300
    subjects:
      - ingest.watermark_owner
  - claim_key: CLAIM-9DAB7CFD71D452EF
    claim_text: an updated image from the same repository and signer must keep it, and so must an instance that no plugin runs for
    role: normative
    status: missing
    span:
      start: 302
      end: 416
    subjects:
      - ingest.watermark_owner
logic_claims:
  - CLAIM-0B58EDAFAB90B95E
  - CLAIM-9DAB7CFD71D452EF
id: REQ-ingest-watermark-owner
type: req
---
Before a sync calls a market-data connector, the core must empty the watermark kept for its instance when the grant no longer approves marketData or fiefInstruments that it approved when the instance last synced, or when the running image comes from another repository or a signer known to be another; an updated image from the same repository and signer must keep it, and so must an instance that no plugin runs for.

## Context

The watermark names instruments the owner holds and those fiefs may trade, which D-93 and D-123 let only an approved plugin know. A watermark from before the origin was kept goes to the plugin that syncs next, which is the one that returned it unless the instance was replaced since. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the fiefs' prices, findings P-3 to P-6, 2026-12-25