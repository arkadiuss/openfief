---
title: Every decision a price band has a part in records which price it used and how old it was
status: open
semantic_text: 'A policy decision that a price band had a part in, whether it allows or denies, records the quote the band judged the intent against, or found too old to: the price, whether it is from the open session, the last close or the last close during a session with no quote, and its age in trading days; with no quote, or no price band in the policy, it records none.'
tags:
  - control-plane
  - decision:D-278
firmness: exploratory
origin:
  kind: agent
  ref: Proposal P-71 in docs/proposals/control-plane.md (commit 40fc4243), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T18:37:54.428Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fbae4757e9739979069c914a559e9d20c64930842f88c343c068e010cba25481
semantic_inventory:
  - claim_key: CLAIM-ECB7FD234CF0254B
    claim_text: 'A policy decision that a price band had a part in, whether it allows or denies, records the quote the band judged the intent against, or found too old to: the price, whether it is from the open session, the last close or the last close during a session with no quote, and its age in trading days'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 295
    subjects:
      - execution.band_quote
  - claim_key: CLAIM-5D10C1FD7E991E23
    claim_text: with no quote, or no price band in the policy, it records none
    role: descriptive
    status: missing
    span:
      start: 297
      end: 359
    subjects:
      - execution.band_quote
logic_claims:
  - CLAIM-ECB7FD234CF0254B
  - CLAIM-5D10C1FD7E991E23
id: REQ-execution-band-quote-recorded
type: req
---
A policy decision that a price band had a part in, whether it allows or denies, records the quote the band judged the intent against, or found too old to: the price, whether it is from the open session, the last close or the last close during a session with no quote, and its age in trading days; with no quote, or no price band in the policy, it records none.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

D-278, docs/DESIGN.md.