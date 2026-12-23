---
title: The latest quote is the latest price the connector has, the last close included, up to five trading days old
status: open
semantic_text: An instrument's latest quote is the latest price the owner's connector has, and its caller says whether that is from the session now open, the last close outside a session or before its first trade, or the last close during a session with no quote, and how many of the instrument's sessions opened after it; all three price an order, a price more than five trading days old is no quote, and a quote whose age contradicts what it is prices nothing.
tags:
  - control-plane
  - proposal:P-71
  - decision:D-243
firmness: exploratory
origin:
  kind: agent
  ref: Proposal P-71 in docs/proposals/control-plane.md (commit 40fc4243), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T18:37:47.338Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cf86855fe4d536a9c4bb2ef9a1361cafb076e8447d97b9938cc02f4d5fe8e798
semantic_inventory:
  - claim_key: CLAIM-843CA8E612A16D38
    claim_text: An instrument's latest quote is the latest price the owner's connector has, and its caller says whether that is from the session now open, the last close outside a session or before its first trade, or the last close during a session with no quote, and how many of the instrument's sessions opened after it
    role: normative
    status: missing
    span:
      start: 0
      end: 306
    subjects:
      - fiefs.latest_quote
  - claim_key: CLAIM-FEDB298383155A07
    claim_text: all three price an order, a price more than five trading days old is no quote, and a quote whose age contradicts what it is prices nothing
    role: descriptive
    status: missing
    span:
      start: 308
      end: 446
    subjects:
      - fiefs.latest_quote
logic_claims:
  - CLAIM-843CA8E612A16D38
  - CLAIM-FEDB298383155A07
id: REQ-fiefs-latest-quote
type: req
---
An instrument's latest quote is the latest price the owner's connector has, and its caller says whether that is from the session now open, the last close outside a session or before its first trade, or the last close during a session with no quote, and how many of the instrument's sessions opened after it; all three price an order, a price more than five trading days old is no quote, and a quote whose age contradicts what it is prices nothing.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A price band when there is no fresh quote. The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21): the ordinary case every morning, and no exception. During a session, where the connector serves no quote from that session for an instrument, which R-37 leaves possible for Warsaw, the band is measured from the last close too, and the policy decision says so. A price more than five trading days old is no quote, and the band denies. The owner's sale (D-266) prices from the same quote.
>
> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.

P-71, D-243, docs/DESIGN.md and docs/proposals/control-plane.md.