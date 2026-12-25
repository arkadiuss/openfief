---
title: A log that hangs holds no writer for good
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-211
semantic_text: A batch of audit entries that has no answer after 30 seconds is given up, and begun again at the writer's next look at the outbox.
rationale: Only one drain writes at a time, so one that never ended would stop the core's writer, and new intents with it, until a restart.
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:43.092Z'
semantic_inventory:
  - claim_key: CLAIM-296E7AF181296E68
    claim_text: A batch of audit entries that has no answer after 30 seconds is given up, and begun again at the writer's next look at the outbox
    role: descriptive
    status: missing
    span:
      start: 0
      end: 129
    subjects:
      - identity.audit_batch_time
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bd5b9d5d96fa184b89ab125ab48df88f03e1ce01ebdb7998e617256e8326e463
logic_claims:
  - CLAIM-296E7AF181296E68
id: REQ-identity-audit-batch-time-limit
type: req
---
A batch of audit entries that has no answer after 30 seconds is given up, and begun again at the writer's next look at the outbox.

## Context

Only one drain writes at a time, so one that never ended would stop the core's writer, and new intents with it, until a restart.

## Source

> **[D-211]** An append-only audit log records every change of state and every access event

docs/DESIGN.md, D-211, with the coordinator session's findings of 2026-12-25.