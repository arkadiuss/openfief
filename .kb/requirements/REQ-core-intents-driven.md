---
title: The core goes over the waiting intents every five seconds while trading is on
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-240
  - decision:D-248
semantic_text: While trading is on the core goes over the intents that hold a reservation and are no order yet every five seconds, and has each routed or ended that can be.
rationale: 'A core that stopped, or a rule that couldn''t be read, leaves intents behind that nobody submits again. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26
  recorded_at: '2026-12-26T03:25:05.000Z'
semantic_inventory:
  - claim_key: CLAIM-B3AB50F2A84FE8C8
    claim_text: While trading is on the core goes over the intents that hold a reservation and are no order yet every five seconds, and has each routed or ended that can be
    role: descriptive
    status: missing
    span:
      start: 0
      end: 156
    subjects:
      - core.intents_driven
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3d4b569f964026a28e262ea0d89386874709bf462d7d1d6d80b9cf8029c2f6af
logic_claims:
  - CLAIM-B3AB50F2A84FE8C8
id: REQ-core-intents-driven
type: req
---
While trading is on the core goes over the intents that hold a reservation and are no order yet every five seconds, and has each routed or ended that can be.

## Context

A core that stopped, or a rule that couldn't be read, leaves intents behind that nobody submits again. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26.