---
title: A connector instance must count as catching up only while its first sync runs or after a sync that left more to deliver, and no longer once three syncs in a row failed, its next sync is an hour overdue or it has caught up for 24 hours.
status: open
firmness: exploratory
tags:
  - attention
  - connectors
semantic_text: A connector instance must count as catching up only while its first sync runs or after a sync that left more to deliver, and no longer once three syncs in a row failed, its next sync is an hour overdue or it has caught up for 24 hours.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. A source that fails for good must still show as a gap, an uninstalled instance is never synced again, and a connector that always says it has more must not hide an outage.'
origin:
  kind: agent
  ref: The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-29T23:50:46.000Z'
semantic_inventory:
  - claim_key: CLAIM-CE0339AB2F562312
    claim_text: A connector instance must count as catching up only while its first sync runs or after a sync that left more to deliver, and no longer once three syncs in a row failed, its next sync is an hour overdue or it has caught up for 24 hours
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 234
    subjects:
      - ingest.catching_up_state
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b36cb479fd480a021fbae7abcfe4e086109bb3cd6777eccec3ab37fbe0dc3fe5
logic_claims:
  - CLAIM-CE0339AB2F562312
id: REQ-ingest-catching-up-state
type: req
---
A connector instance must count as catching up only while its first sync runs or after a sync that left more to deliver, and no longer once three syncs in a row failed, its next sync is an hour overdue or it has caught up for 24 hours.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. A source that fails for good must still show as a gap, an uninstalled instance is never synced again, and a connector that always says it has more must not hide an outage.

## Source

The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md.