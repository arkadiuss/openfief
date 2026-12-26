---
title: No fief becomes active while agents are off
status: open
firmness: exploratory
tags:
  - fiefs
  - agents
  - decision:D-212
semantic_text: A fief must not become active, by its first activation or by the owner's reactivation, unless the switch for agents and models and the Agents toggle are known to be on.
rationale: The check stands where both ways pass, inside their transaction. It doesn't ask whether SpiceDB answers at that moment, since activating starts nothing; waking an agent asks that.
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T13:28:28.979Z'
semantic_inventory:
  - claim_key: CLAIM-4DFB10735A856D28
    claim_text: A fief must not become active, by its first activation or by the owner's reactivation, unless the switch for agents and models and the Agents toggle are known to be on
    role: exception
    status: missing
    span:
      start: 0
      end: 167
    subjects:
      - fiefs.activation_switch
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 32d73f8e00045c517075d71ccc7cbb4619738cc500f4d3130b5e5b657291e202
logic_claims:
  - CLAIM-4DFB10735A856D28
id: REQ-fiefs-activation-needs-agents-on
type: req
---
A fief must not become active, by its first activation or by the owner's reactivation, unless the switch for agents and models and the Agents toggle are known to be on.

## Context

The check stands where both ways pass, inside their transaction. It doesn't ask whether SpiceDB answers at that moment, since activating starts nothing; waking an agent asks that.

## Source

The coordinator session's brief, 2026-12-24, on D-212, docs/DESIGN.md: no fief is activated while the toggle is off, an unknown answer counts as off, and a reactivation by the owner's re-approval is an activation too.