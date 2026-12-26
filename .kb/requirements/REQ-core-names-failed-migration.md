---
title: The log names the migration that fails
status: open
firmness: exploratory
tags:
  - core
  - decision:D-161
semantic_text: While a migration of its database fails, the core must log its schema and file with PostgreSQL's error code, and never the database's message.
rationale: 'The core tries again for ever, and without the file nobody can tell what is wrong. The message may quote a row (GR-12). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Ground rule GR-12 and author decision D-161 in section 4 of docs/DESIGN.md, with the review of the core's start, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T23:04:29.000Z'
semantic_inventory:
  - claim_key: CLAIM-DF872D8A6823C388
    claim_text: While a migration of its database fails, the core must log its schema and file with PostgreSQL's error code, and never the database's message
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 141
    subjects:
      - core.stuck_upgrade
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d212f63efc48d8b36dc04c3ad92b838d889400ed9e75ddc56f56bbb26e781a37
logic_claims:
  - CLAIM-DF872D8A6823C388
id: REQ-core-names-failed-migration
type: req
---
While a migration of its database fails, the core must log its schema and file with PostgreSQL's error code, and never the database's message.

## Context

The core tries again for ever, and without the file nobody can tell what is wrong. The message may quote a row (GR-12). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Ground rule GR-12 and author decision D-161 in section 4 of docs/DESIGN.md, with the review of the core's start, relayed by the coordinator session, 2026-12-26.