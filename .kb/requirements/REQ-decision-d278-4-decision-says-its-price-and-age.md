---
title: Each policy decision says which price it used and how old it was.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-278#4
origin:
  kind: import
  ref: design-decisions:D-278#4
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Each policy decision says which price it used and how old it was.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 046f23e8af6359093a935ed9995d25fb4a5717b729a2667a567eac993bfedd43
semantic_inventory:
  - claim_key: CLAIM-F4ACF9E07549C1A5
    claim_text: Each policy decision says which price it used and how old it was
    role: descriptive
    status: missing
    span:
      start: 0
      end: 64
    subjects:
      - execution.decision_price
logic_claims:
  - CLAIM-F4ACF9E07549C1A5
id: REQ-decision-d278-4-decision-says-its-price-and-age
type: req
---
Each policy decision says which price it used and how old it was.

## Context

Reason not stated beyond the decision's own text.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

docs/DESIGN.md, D-278.