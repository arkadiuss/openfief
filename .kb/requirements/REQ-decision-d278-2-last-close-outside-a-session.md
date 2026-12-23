---
title: Outside a session, and before a session's first trade, the latest quote is the last close.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-278#2
origin:
  kind: import
  ref: design-decisions:D-278#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Outside a session, and before a session's first trade, the latest quote is the last close.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3d4bb9fada4a8272258ec85be98b21082d5b33c2592343d207fe0cdd587d22c1
semantic_inventory:
  - claim_key: CLAIM-16EFE381F5282AD8
    claim_text: Outside a session, and before a session's first trade, the latest quote is the last close
    role: normative
    status: missing
    span:
      start: 0
      end: 89
    subjects:
      - fiefs.quote_outside_session
logic_claims:
  - CLAIM-16EFE381F5282AD8
id: REQ-decision-d278-2-last-close-outside-a-session
type: req
---
Outside a session, and before a session's first trade, the latest quote is the last close.

## Context

Reason not stated beyond the decision's own text.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

docs/DESIGN.md, D-278.