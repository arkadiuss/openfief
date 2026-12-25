---
title: An entry of the trading names who made the change
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-250
semantic_text: An audit entry of the agents' trading names as its actor the owner's session, the agent, the broker or the core, whichever made the change.
rationale: A change on an approval is the core's, since the approval's own entries name the session and the passkey, and this one names the approval.
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:54:28.819Z'
semantic_inventory:
  - claim_key: CLAIM-60A765FE4D3145F0
    claim_text: An audit entry of the agents' trading names as its actor the owner's session, the agent, the broker or the core, whichever made the change
    role: descriptive
    status: missing
    span:
      start: 0
      end: 138
    subjects:
      - core.trading_entry_actor
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 08aa7efe6bee6f3336eacf810e00d766713525075b4459730d05a912d68fef2a
logic_claims:
  - CLAIM-60A765FE4D3145F0
id: REQ-core-trading-audit-actors
type: req
---
An audit entry of the agents' trading names as its actor the owner's session, the agent, the broker or the core, whichever made the change.

## Context

A change on an approval is the core's, since the approval's own entries name the session and the passkey, and this one names the approval.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID with the thesis version and, where known, the model behind it; amounts stay in the records the entries name.

docs/DESIGN.md, section 4, D-250