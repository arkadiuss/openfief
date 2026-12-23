---
title: During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-278#3
origin:
  kind: import
  ref: design-decisions:D-278#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1d2dd41d8caa19ddcd674441d98e475fd8527e89e2f0205ebce05432a6b7dc9b
semantic_inventory:
  - claim_key: CLAIM-1678F15F1425F4EC
    claim_text: During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close
    role: descriptive
    status: missing
    span:
      start: 0
      end: 128
    subjects:
      - execution.band_in_session
logic_claims:
  - CLAIM-1678F15F1425F4EC
id: REQ-decision-d278-3-last-close-in-a-session-without-a-quote
type: req
---
During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close.

## Context

Reason not stated beyond the decision's own text.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

docs/DESIGN.md, D-278.