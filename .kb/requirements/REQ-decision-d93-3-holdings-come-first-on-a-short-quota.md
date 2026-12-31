---
title: Where a market-data connector's quota runs short, the instruments the owner holds and the model portfolio's targets come before those of fiefs and the watch list.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-93#3
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: Where a market-data connector's quota runs short, the instruments the owner holds and the model portfolio's targets come before those of fiefs and the watch list.
origin:
  kind: import
  ref: design-decisions:D-93#3
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-83D35C057357DE9C
    claim_text: Where a market-data connector's quota runs short, the instruments the owner holds and the model portfolio's targets come before those of fiefs and the watch list
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 161
    subjects:
      - ingest.holdings_come_first_on_a_short_quota
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 68282f7d83b979608b3ddae2ee739b3d5d226e2e598a00f6673e59958cb56134
logic_claims:
  - CLAIM-83D35C057357DE9C
id: REQ-decision-d93-3-holdings-come-first-on-a-short-quota
type: req
---
Where a market-data connector's quota runs short, the instruments the owner holds and the model portfolio's targets come before those of fiefs and the watch list.

## Context

The portfolio's value depends on the first two. The core only tells the connector which are the fiefs' own. The connector keeps the order.

## Source

> Where a connector's quota runs short, holdings and model targets come first.

docs/DESIGN.md, D-93.