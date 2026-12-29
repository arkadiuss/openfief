---
title: When a connector says in a sync's answer that it has more to deliver, the core must sync the instance again at once instead of after the interval.
status: open
firmness: exploratory
tags:
  - connectors
semantic_text: When a connector says in a sync's answer that it has more to deliver, the core must sync the instance again at once instead of after the interval.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. It is the exception to the interval in REQ-ingest-scheduler-when-due: the treasury-bonds connector brings at most four years of CPI a sync (D-104), so with six hours between syncs a fresh install valued older bonds only after most of a day.'
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md'
  recorded_at: '2026-12-29T19:36:31.000Z'
semantic_inventory:
  - claim_key: CLAIM-A288EEA63E1DCB0F
    claim_text: When a connector says in a sync's answer that it has more to deliver, the core must sync the instance again at once instead of after the interval
    role: condition
    status: missing
    span:
      start: 0
      end: 145
    subjects:
      - ingest.catch_up
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ab9aedff90ead7b18ad50b6021846d07ee9f3b5cf5d4b4372839105774d69643
logic_claims:
  - CLAIM-A288EEA63E1DCB0F
id: REQ-ingest-catch-up-at-once
type: req
---
When a connector says in a sync's answer that it has more to deliver, the core must sync the instance again at once instead of after the interval.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. It is the exception to the interval in REQ-ingest-scheduler-when-due: the treasury-bonds connector brings at most four years of CPI a sync (D-104), so with six hours between syncs a fresh install valued older bonds only after most of a day.

## Source

The author's report of 2026-12-29 on the first real deployment: an EDO0932 lot held the bond account back while CPI arrived four years every six hours; D-104 and D-49 in docs/DESIGN.md.