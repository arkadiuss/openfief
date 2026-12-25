---
title: A sold holding is asked for until its last close is final
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The core must keep asking market-data connectors for an instrument whose holding ended, also one that began on the same day, until a close from after its last held day is stored, for at most 10 days after that day.
origin:
  kind: agent
  ref: Coordinator session's findings in the fief's value, 2026-12-25
  recorded_at: '2026-12-25T18:50:08.762Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c28aa111144b1627fd1ffc8aa23470cc4bc2da2995d8612f3a4b8f19a746ad4e
semantic_inventory:
  - claim_key: CLAIM-D0EE95DB171A3E65
    claim_text: The core must keep asking market-data connectors for an instrument whose holding ended, also one that began on the same day, until a close from after its last held day is stored, for at most 10 days after that day
    role: normative
    status: missing
    span:
      start: 0
      end: 213
    subjects:
      - ingest.ended_holding_requests
logic_claims:
  - CLAIM-D0EE95DB171A3E65
id: REQ-ingest-ended-holdings-priced
type: req
---
The core must keep asking market-data connectors for an instrument whose holding ended, also one that began on the same day, until a close from after its last held day is stored, for at most 10 days after that day.

## Context

A connector reads the newest day again only while it is asked for the instrument, so without this the close a sold holding was last valued by could stay a partial one. A suspended or barely traded instrument may miss a late correction of its last close. The bound keeps old sales and delisted instruments from using up a small request limit. The 10 days are ours: no exchange the plugin covers closes for that long. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's findings in the fief's value, 2026-12-25