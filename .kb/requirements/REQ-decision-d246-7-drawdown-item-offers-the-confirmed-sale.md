---
title: When a fief is suspended at its drawdown limit, an attention item offers the same separately confirmed sale as after a kill.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-246#7
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: When a fief is suspended at its drawdown limit, an attention item offers the same separately confirmed sale as after a kill.
origin:
  kind: import
  ref: design-decisions:D-246#7
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-C17238A5F70EC07A
    claim_text: When a fief is suspended at its drawdown limit, an attention item offers the same separately confirmed sale as after a kill
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 123
    subjects:
      - fiefs.drawdown_item_offers_the_confirmed_sale
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 67353a6c19948c0afe78a66ba91dd79e4d30e3e708f2b8bc40c3dbb1d63e5d5c
logic_claims:
  - CLAIM-C17238A5F70EC07A
id: REQ-decision-d246-7-drawdown-item-offers-the-confirmed-sale
type: req
---
When a fief is suspended at its drawdown limit, an attention item offers the same separately confirmed sale as after a kill.

## Context

`REQ-decision-d246-2` and `-3` cover the suspension and that nothing sells by itself.

## Source

> When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale.

docs/DESIGN.md, D-246.