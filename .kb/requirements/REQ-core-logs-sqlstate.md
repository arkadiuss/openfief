---
title: The core must log a database error it can't classify with its SQLSTATE.
status: open
firmness: exploratory
tags:
  - privacy
semantic_text: The core must log a database error it can't classify with its SQLSTATE.
rationale: The shipped database doesn't log errors (REQ-deploy-database-log-no-row), so the core's line is where the owner learns what failed.
origin:
  kind: agent
  ref: Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29
  recorded_at: '2026-12-29T18:43:10.000Z'
semantic_inventory:
  - claim_key: CLAIM-D730F5EB127BE993
    claim_text: The core must log a database error it can't classify with its SQLSTATE
    role: normative
    status: missing
    span:
      start: 0
      end: 70
    subjects:
      - core.database_error_line
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 87c951b8fdfdab922c77361045f65178a0b1e80d76a1170cbe585f45ad3d28ea
logic_claims:
  - CLAIM-D730F5EB127BE993
id: REQ-core-logs-sqlstate
type: req
---
The core must log a database error it can't classify with its SQLSTATE.

## Context

The shipped database doesn't log errors (REQ-deploy-database-log-no-row), so the core's line is where the owner learns what failed.

## Source

Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29.