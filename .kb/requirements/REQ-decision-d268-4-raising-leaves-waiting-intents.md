---
title: Raising the mode never changes an intent already waiting.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-268#4
origin:
  kind: import
  ref: design-decisions:D-268#4
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Raising the mode never changes an intent already waiting.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 959ac950b4390de9589ea3c2eedae31daf2e52b88935ff96e16115368f62db20
semantic_inventory:
  - claim_key: CLAIM-D96EA1EE1C8F0C31
    claim_text: Raising the mode never changes an intent already waiting
    role: descriptive
    status: missing
    span:
      start: 0
      end: 56
    subjects:
      - execution.mode_raised
logic_claims:
  - CLAIM-D96EA1EE1C8F0C31
id: REQ-decision-d268-4-raising-leaves-waiting-intents
type: req
---
Raising the mode never changes an intent already waiting.

## Context

Reason not stated beyond the decision's own text.

## Source

> The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under. Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising the mode never changes an intent already waiting.

docs/DESIGN.md, D-268.