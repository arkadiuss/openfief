---
title: An MCP call says so when the core can't check what its token may read
status: open
firmness: exploratory
tags:
  - views
  - mcp
semantic_text: While the core can't check what a token may read, an MCP tool call that reads the record must fail with a text that says so and points the owner to the core's log, and must not say what is missing.
rationale: A failed read looks like a fault of the call or the token otherwise. What is missing in the installation is the owner's to know, not a token holder's.
origin:
  kind: agent
  ref: The coordinator session's brief on a missing SpiceDB key, 2026-12-24
  recorded_at: '2026-12-25T14:57:25.213Z'
semantic_inventory:
  - claim_key: CLAIM-B9869FF187DD41FB
    claim_text: While the core can't check what a token may read, an MCP tool call that reads the record must fail with a text that says so
    role: normative
    status: missing
    span:
      start: 0
      end: 123
    subjects:
      - views.mcp_rights_unknown
  - claim_key: CLAIM-99989E0CB3CC1F29
    claim_text: points the owner to the core's log, and must not say what is missing
    role: normative
    status: ontology_gap
    span:
      start: 128
      end: 196
    subjects:
      - views.mcp_rights_unknown
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b3422b804a3ec267b62619e56cff7b2e1a43c5e520dff8564dca71ad87fccfbb
logic_claims:
  - CLAIM-B9869FF187DD41FB
  - CLAIM-99989E0CB3CC1F29
id: REQ-views-mcp-says-rights-unknown
type: req
---
While the core can't check what a token may read, an MCP tool call that reads the record must fail with a text that says so and points the owner to the core's log, and must not say what is missing.

## Context

A failed read looks like a fault of the call or the token otherwise. What is missing in the installation is the owner's to know, not a token holder's.

## Source

The coordinator session's brief, 2026-12-24: when the SpiceDB key is missing, the reason is logged once and the MCP tool error says so, without detail for a token's holder.