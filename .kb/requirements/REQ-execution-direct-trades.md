---
title: A direct trade is booked outside any fief and suspends the fiefs it leaves short
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: A fill the broker reports without a reference of the gateway's is booked on its account once, outside any fief, and announced; the account is compared in the same run, and a fief that the trade left short is suspended without waiting, unless the broker's figures show something that the ledger lacks.
rationale: D-281 calls such a fill a direct trade. Once it is booked the ledger itself says whether the account still covers its fiefs, so nothing has to be waited for. When the figures show cash or units that the ledger lacks, the trade may have been paid with those. A fill that can't be booked as it stands, or whose order can't be told, is kept and announced, since booking it wrong would hide a difference.
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:52.199Z'
semantic_inventory:
  - claim_key: CLAIM-22CC367661256049
    claim_text: A fill the broker reports without a reference of the gateway's is booked on its account once, outside any fief, and announced
    role: descriptive
    status: missing
    span:
      start: 0
      end: 125
    subjects:
      - execution.direct-trades
  - claim_key: CLAIM-2D7A71487CBC1E30
    claim_text: the account is compared in the same run, and a fief that the trade left short is suspended without waiting, unless the broker's figures show something that the ledger lacks
    role: exception
    status: ontology_gap
    span:
      start: 127
      end: 299
    subjects:
      - execution.direct-trades
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1c165cb56a5babfcfff92a20ff65cb3ee4affa1ecf8a40d1dd0d93d4b568ddc9
logic_claims:
  - CLAIM-22CC367661256049
  - CLAIM-2D7A71487CBC1E30
id: REQ-execution-direct-trades
type: req
---
A fill the broker reports without a reference of the gateway's is booked on its account once, outside any fief, and announced; the account is compared in the same run, and a fief that the trade left short is suspended without waiting, unless the broker's figures show something that the ledger lacks.

## Context

D-281 calls such a fill a direct trade. Once it is booked the ledger itself says whether the account still covers its fiefs, so nothing has to be waited for. When the figures show cash or units that the ledger lacks, the trade may have been paid with those. A fill that can't be booked as it stands, or whose order can't be told, is kept and announced, since booking it wrong would hide a difference.

## Source

> **[D-281]** A direct trade is booked on the account outside any fief, as a fill for a closed fief is (D-247), and raises an attention item (D-130) at once. It suspends every fief it leaves short.

Author decision D-281 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review's findings, 2026-12-24.