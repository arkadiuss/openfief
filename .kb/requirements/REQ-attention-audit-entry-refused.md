---
title: The item tells a refused audit entry from an outage
status: open
firmness: exploratory
tags:
  - attention
  - decision:D-211
semantic_text: While the audit log refuses an entry for what it says, the attention item of an audit log that is behind says how many it refuses, that this is a fault in OpenFief and not an outage, and that the core's log has the reason.
rationale: An outage ends by itself or with a repair of the database. A refused entry waits until OpenFief is mended, and the gateway takes no new orders meanwhile, so the owner has to know which it is.
origin:
  kind: agent
  ref: Coordinator session's decision on an audit entry the log refuses, 2026-12-25
  recorded_at: '2026-12-25T15:30:58.920Z'
semantic_inventory:
  - claim_key: CLAIM-86ED6152DF9AC409
    claim_text: While the audit log refuses an entry for what it says, the attention item of an audit log that is behind says how many it refuses, that this is a fault in OpenFief and not an outage, and that the core's log has the reason
    role: descriptive
    status: missing
    span:
      start: 0
      end: 221
    subjects:
      - attention.audit_refused_words
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 73ea65031c25660132b634c5c276018d4016716b9ce51f14294445804789ddcd
logic_claims:
  - CLAIM-86ED6152DF9AC409
id: REQ-attention-audit-entry-refused
type: req
---
While the audit log refuses an entry for what it says, the attention item of an audit log that is behind says how many it refuses, that this is a fault in OpenFief and not an outage, and that the core's log has the reason.

## Context

An outage ends by itself or with a repair of the database. A refused entry waits until OpenFief is mended, and the gateway takes no new orders meanwhile, so the owner has to know which it is.

## Source

> **[D-211]** An append-only audit log records every change of state and every access event

docs/DESIGN.md, D-211, with the coordinator session's decision of 2026-12-25.