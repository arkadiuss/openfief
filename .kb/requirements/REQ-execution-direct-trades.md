---
title: A direct trade is booked outside any fief and suspends the fiefs it leaves short
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: A fill the broker reports without a reference of the gateway's is booked on its account once, outside any fief, and announced; the account is compared in the same run, and a fief that the trade left short is suspended without waiting.
rationale: D-281 calls such a fill a direct trade. Once it is booked the ledger itself says whether the account still covers its fiefs, so nothing has to be waited for. A fill that can't be booked as it stands, or whose order can't be told, is kept and announced, since booking it wrong would hide a difference.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:55:03.046Z'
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
  - claim_key: CLAIM-17DD432A8E9E6F75
    claim_text: the account is compared in the same run, and a fief that the trade left short is suspended without waiting
    role: descriptive
    status: missing
    span:
      start: 127
      end: 233
    subjects:
      - execution.direct-trades
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8dd23b3413493f18839f3c7e130a5d954854b4765b738d717b6af9845bb3c095
logic_claims:
  - CLAIM-22CC367661256049
  - CLAIM-17DD432A8E9E6F75
id: REQ-execution-direct-trades
type: req
---
A fill the broker reports without a reference of the gateway's is booked on its account once, outside any fief, and announced; the account is compared in the same run, and a fief that the trade left short is suspended without waiting.

## Context

D-281 calls such a fill a direct trade. Once it is booked the ledger itself says whether the account still covers its fiefs, so nothing has to be waited for. A fill that can't be booked as it stands, or whose order can't be told, is kept and announced, since booking it wrong would hide a difference.

## Source

> **[D-281]** The comparison of orders decides first: a difference in one of the gateway's own orders [...] belongs to that order's fief and suspends it, also when the account shows a surplus. [...] A direct trade is booked on the account outside any fief, as a fill for a closed fief is (D-247), and raises an attention item (D-130) at once. It suspends every fief it leaves short.

Author decisions D-280 and D-281 in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.