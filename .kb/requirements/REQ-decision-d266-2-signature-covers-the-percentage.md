---
title: 'The owner''s signature on that sale covers the percentage, not the prices shown: each limit price is worked out from the latest quote at the moment of signing, but for a holding without a quote, where it covers the lowest price the owner typed.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-266#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: 'The owner''s signature on that sale covers the percentage, not the prices shown: each limit price is worked out from the latest quote at the moment of signing, but for a holding without a quote, where it covers the lowest price the owner typed.'
origin:
  kind: import
  ref: design-decisions:D-266#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-F45E7EF69BBAB51F
    claim_text: 'The owner''s signature on that sale covers the percentage, not the prices shown: each limit price is worked out from the latest quote at the moment of signing, but for a holding without a quote, where it covers the lowest price the owner typed'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 242
    subjects:
      - fiefs.signature_covers_the_percentage
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4f3f5a32676119bf68117fe76c6a1de29b3fa8bafbcb7d0d365dfb43ef808b31
logic_claims:
  - CLAIM-F45E7EF69BBAB51F
id: REQ-decision-d266-2-signature-covers-the-percentage
type: req
---
The owner's signature on that sale covers the percentage, not the prices shown: each limit price is worked out from the latest quote at the moment of signing, but for a holding without a quote, where it covers the lowest price the owner typed.

## Context

A price that moved while the owner read the page doesn't void their signature, and the sale isn't priced by an old quote.

## Source

> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. The owner's signature covers the percentage, not the prices shown: each limit price is worked out from the latest quote at the moment of signing. For a holding without a quote the owner types the lowest price, and the signature covers it. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.

docs/DESIGN.md, D-266.