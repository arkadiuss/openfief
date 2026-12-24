---
title: The owner's sale prices from the same quote.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-278#6
origin:
  kind: import
  ref: design-decisions:D-278#6
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: The owner's sale prices from the same quote.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 31b991a2615f8e990a3f7fd4d7f78a1198e8e4445a9f386ec5fd8c302ffa1993
semantic_inventory:
  - claim_key: CLAIM-2EED83AAF529B601
    claim_text: The owner's sale prices from the same quote
    role: descriptive
    status: missing
    span:
      start: 0
      end: 43
    subjects:
      - fiefs.sale_quote
logic_claims:
  - CLAIM-2EED83AAF529B601
id: REQ-decision-d278-6-owners-sale-prices-from-the-same-quote
type: req
---
The owner's sale prices from the same quote.

## Context

Reason not stated beyond the decision's own text.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

docs/DESIGN.md, D-278.