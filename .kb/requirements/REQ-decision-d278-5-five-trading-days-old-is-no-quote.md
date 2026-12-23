---
title: 'A price more than five trading days old is no quote: an intent an agent sends is rejected, and an approval isn''t taken until there is one.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-278#5
origin:
  kind: import
  ref: design-decisions:D-278#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: 'A price more than five trading days old is no quote: an intent an agent sends is rejected, and an approval isn''t taken until there is one.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 12364150d33f580ab9cbd47e1d21e8955c56b5dd76806d05219ed5f0e46c751a
semantic_inventory:
  - claim_key: CLAIM-2A8ACCEA496C1A98
    claim_text: 'A price more than five trading days old is no quote: an intent an agent sends is rejected, and an approval isn''t taken until there is one'
    role: normative
    status: missing
    span:
      start: 0
      end: 137
    subjects:
      - execution.quote_too_old
logic_claims:
  - CLAIM-2A8ACCEA496C1A98
id: REQ-decision-d278-5-five-trading-days-old-is-no-quote
type: req
---
A price more than five trading days old is no quote: an intent an agent sends is rejected, and an approval isn't taken until there is one.

## Context

Reason not stated beyond the decision's own text.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

docs/DESIGN.md, D-278.