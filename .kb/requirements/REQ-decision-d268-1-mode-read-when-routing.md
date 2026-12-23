---
title: The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-268#1
origin:
  kind: import
  ref: design-decisions:D-268#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 274aec00a8a51a44a0b86cb8da2c15a78c150fcf3e1a71db779277900591634d
semantic_inventory:
  - claim_key: CLAIM-F67B1620B579D787
    claim_text: The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under
    role: normative
    status: missing
    span:
      start: 0
      end: 115
    subjects:
      - execution.mode_read
logic_claims:
  - CLAIM-F67B1620B579D787
id: REQ-decision-d268-1-mode-read-when-routing
type: req
---
The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under.

## Context

Reason not stated beyond the decision's own text.

## Source

> The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under. Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising the mode never changes an intent already waiting.

docs/DESIGN.md, D-268.