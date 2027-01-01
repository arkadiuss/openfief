---
title: The core must stop syncing an instance at once when a sync leaves its watermark unchanged or ten syncs ran in a row.
status: open
firmness: exploratory
tags:
  - connectors
semantic_text: The core must stop syncing an instance at once when a sync leaves its watermark unchanged or ten syncs ran in a row.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. A connector''s mistake must not make the core sync without end, and ten syncs of the pl-treasury-bonds connector stay under GUS''s 100 requests in 15 minutes.'
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md'
  recorded_at: '2026-12-29T19:36:31.000Z'
semantic_inventory:
  - claim_key: CLAIM-CEB1497DE4386D3D
    claim_text: The core must stop syncing an instance at once when a sync leaves its watermark unchanged or ten syncs ran in a row
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 115
    subjects:
      - ingest.catch_up_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: da67e881254a60a83c5cf49c099ec52ac80cde13e21507d14fac80ee7af0755c
logic_claims:
  - CLAIM-CEB1497DE4386D3D
id: REQ-ingest-catch-up-ends
type: req
---
The core must stop syncing an instance at once when a sync leaves its watermark unchanged or ten syncs ran in a row.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. A connector's mistake must not make the core sync without end, and ten syncs of the pl-treasury-bonds connector stay under GUS's 100 requests in 15 minutes.

## Source

The author's report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md.