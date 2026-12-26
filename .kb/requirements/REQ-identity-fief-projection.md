---
title: SpiceDB holds each fief as it is stored, and is repaired both ways
status: open
firmness: exploratory
tags:
  - identity
  - agents
  - decision:D-261
semantic_text: Each change of a fief's lifecycle must be written to SpiceDB after it is stored, and a reconcile must add the fiefs SpiceDB lacks and remove the relationships no stored fief has; until SpiceDB holds a fief, every check on it is refused.
rationale: The write is a job enqueued in the change's transaction, so no change, a kill least of all, waits for SpiceDB and a change that rolls back writes nothing. The core starts none of it until it serves fiefs.
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T15:29:48.968Z'
semantic_inventory:
  - claim_key: CLAIM-A21B9AD7A3C2A8E3
    claim_text: Each change of a fief's lifecycle must be written to SpiceDB after it is stored
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 79
    subjects:
      - identity.fief_projection
  - claim_key: CLAIM-50C21C522E482C8B
    claim_text: a reconcile must add the fiefs SpiceDB lacks and remove the relationships no stored fief has
    role: normative
    status: ontology_gap
    span:
      start: 85
      end: 177
    subjects:
      - identity.fief_projection
  - claim_key: CLAIM-9640B7E941A690E0
    claim_text: until SpiceDB holds a fief, every check on it is refused
    role: descriptive
    status: missing
    span:
      start: 179
      end: 235
    subjects:
      - identity.fief_projection
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cb3741a1b012bd5e42db18ea06446d926c1bdbfc17154c890f5c722ef72a812f
logic_claims:
  - CLAIM-A21B9AD7A3C2A8E3
  - CLAIM-50C21C522E482C8B
  - CLAIM-9640B7E941A690E0
id: REQ-identity-fief-projection
type: req
---
Each change of a fief's lifecycle must be written to SpiceDB after it is stored, and a reconcile must add the fiefs SpiceDB lacks and remove the relationships no stored fief has; until SpiceDB holds a fief, every check on it is refused.

## Context

The write is a job enqueued in the change's transaction, so no change, a kill least of all, waits for SpiceDB and a change that rolls back writes nothing. The core starts none of it until it serves fiefs.

## Source

The coordinator session's brief, 2026-12-24, on D-163 and D-261, docs/DESIGN.md: a fief's account, thesis and agent, written from its events, with a reconciler that repairs what an outage or a crash lost, both ways; until it is there every check on that fief is refused.