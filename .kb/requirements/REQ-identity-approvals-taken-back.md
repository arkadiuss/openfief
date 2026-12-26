---
title: The owner can take every approval back as they sign out
status: open
firmness: exploratory
tags:
  - identity
  - approvals
  - fiefs
  - execution
semantic_text: When the owner signs out everywhere, the built-in UI must let them choose to take their approvals back, which must be off until they choose it; from the commit of that sign-out, no open request may be approved and no approval, whichever passkey signed it, may activate a fief or send an order for the first time; and what was already acted on must stand.
rationale: The owner signs out everywhere when a session or a device may be in other hands, and can then not tell which approvals were theirs. It is a choice, since otherwise a lost phone would undo decisions they stand by. An order that only waits for its approval waits on, since D-249 doesn't name the sign-out among what releases one.
origin:
  kind: agent
  ref: Coordinator session's brief on what a kill and a sign-out end, 2026-12-25
  recorded_at: '2026-12-26T01:17:07.954Z'
semantic_inventory:
  - claim_key: CLAIM-1E2641DC59FC193A
    claim_text: When the owner signs out everywhere, the built-in UI must let them choose to take their approvals back, which must be off until they choose it
    role: condition
    status: missing
    span:
      start: 0
      end: 142
    subjects:
      - identity.approvals_taken_back
  - claim_key: CLAIM-46779706D2CB8602
    claim_text: from the commit of that sign-out, no open request may be approved and no approval, whichever passkey signed it, may activate a fief or send an order for the first time
    role: descriptive
    status: missing
    span:
      start: 144
      end: 311
    subjects:
      - identity.approvals_taken_back
  - claim_key: CLAIM-8FA3D4AA8A6EE830
    claim_text: and what was already acted on must stand
    role: normative
    status: ontology_gap
    span:
      start: 313
      end: 353
    subjects:
      - identity.approvals_taken_back
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9fc1fc0deb2f577274de9951a47ac1e0320e078f0df8416e0434e75e6dd7cf4e
logic_claims:
  - CLAIM-1E2641DC59FC193A
  - CLAIM-46779706D2CB8602
  - CLAIM-8FA3D4AA8A6EE830
id: REQ-identity-approvals-taken-back
type: req
---
When the owner signs out everywhere, the built-in UI must let them choose to take their approvals back, which must be off until they choose it; from the commit of that sign-out, no open request may be approved and no approval, whichever passkey signed it, may activate a fief or send an order for the first time; and what was already acted on must stand.

## Context

The owner signs out everywhere when a session or a device may be in other hands, and can then not tell which approvals were theirs. It is a choice, since otherwise a lost phone would undo decisions they stand by. An order that only waits for its approval waits on, since D-249 doesn't name the sign-out among what releases one.

## Source

> when the owner signs out every session they can ALSO take the approvals back. That ends every open request and voids every approval not yet applied, whichever passkey signed it, so a fief approved and not active goes back to proposed. It is a choice in the sign-out, not automatic.

Coordinator session's brief on what a kill and a sign-out end, 2026-12-25; D-276.