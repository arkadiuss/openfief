---
title: Lowering the mode doesn't touch orders already routed, which a kill stops.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-268#3
origin:
  kind: import
  ref: design-decisions:D-268#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Lowering the mode doesn't touch orders already routed, which a kill stops.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c9cd4b0580413fdc14e357ba8a9c90c5a144f523e7e46f261276af41a16a6555
semantic_inventory:
  - claim_key: CLAIM-B692A2FA75ABBE78
    claim_text: Lowering the mode doesn't touch orders already routed, which a kill stops
    role: descriptive
    status: missing
    span:
      start: 0
      end: 73
    subjects:
      - execution.mode_lowered_routed
logic_claims:
  - CLAIM-B692A2FA75ABBE78
id: REQ-decision-d268-3-lowering-leaves-routed-orders
type: req
---
Lowering the mode doesn't touch orders already routed, which a kill stops.

## Context

Reason not stated beyond the decision's own text.

## Source

> The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under. Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising the mode never changes an intent already waiting.

docs/DESIGN.md, D-268.