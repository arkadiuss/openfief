---
title: 'Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-268#2
origin:
  kind: import
  ref: design-decisions:D-268#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: 'Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2d55838e049845fa7c68047531e711c3b7675b8299a726684bd5b5ab50465f85
semantic_inventory:
  - claim_key: CLAIM-9E5E47DDE4592AA9
    claim_text: 'Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 120
    subjects:
      - execution.mode_lowered
  - claim_key: CLAIM-B97E7D6882C7420B
    claim_text: to draft-only, reserved and waiting intents are released
    role: descriptive
    status: missing
    span:
      start: 122
      end: 178
    subjects:
      - execution.mode_lowered
logic_claims:
  - CLAIM-9E5E47DDE4592AA9
  - CLAIM-B97E7D6882C7420B
id: REQ-decision-d268-2-lowering-applies-to-every-unrouted-intent
type: req
---
Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released.

## Context

Reason not stated beyond the decision's own text.

## Source

> The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under. Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising the mode never changes an intent already waiting.

docs/DESIGN.md, D-268.