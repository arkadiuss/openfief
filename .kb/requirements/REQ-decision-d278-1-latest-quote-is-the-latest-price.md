---
title: The latest quote is the latest price the connector has.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-278#1
origin:
  kind: import
  ref: design-decisions:D-278#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: The latest quote is the latest price the connector has.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: feeb438c4cf968527609bbf770ecde0a2484515541be2ca42252036835ba0238
semantic_inventory:
  - claim_key: CLAIM-2430D057AAA3118C
    claim_text: The latest quote is the latest price the connector has
    role: descriptive
    status: missing
    span:
      start: 0
      end: 54
    subjects:
      - fiefs.quote_source
logic_claims:
  - CLAIM-2430D057AAA3118C
id: REQ-decision-d278-1-latest-quote-is-the-latest-price
type: req
---
The latest quote is the latest price the connector has.

## Context

Reason not stated beyond the decision's own text.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

docs/DESIGN.md, D-278.