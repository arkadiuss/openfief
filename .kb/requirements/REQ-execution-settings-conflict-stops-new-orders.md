---
title: Settings that conflict stop new orders and nothing else
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-286
  - decision:D-287
semantic_text: While one of its durations is outside its bounds the gateway starts all the same, takes no new intent for an account with a trading connection and sends no agent's order; cancels, fills, comparisons, kills and the owner's own sale go on, and the gateway reports what was set, what it conflicts with and what is used instead.
rationale: The Deployment ends the old core before it starts the new one, so a core that refused to start would leave nobody to cancel the orders open at the broker, book their fills or carry out a kill.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T02:23:40.005Z'
semantic_inventory:
  - claim_key: CLAIM-E502ED204D319778
    claim_text: While one of its durations is outside its bounds the gateway starts all the same, takes no new intent for an account with a trading connection and sends no agent's order
    role: descriptive
    status: missing
    span:
      start: 0
      end: 169
    subjects:
      - execution.settings_conflict
  - claim_key: CLAIM-95BEA2A53C64F3C9
    claim_text: cancels, fills, comparisons, kills and the owner's own sale go on, and the gateway reports what was set, what it conflicts with and what is used instead
    role: descriptive
    status: missing
    span:
      start: 171
      end: 323
    subjects:
      - execution.settings_conflict
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e350f95ffece2f5b3bec46409b27a8b2b03574d34f78fcaccc668ebf497d969e
logic_claims:
  - CLAIM-E502ED204D319778
  - CLAIM-95BEA2A53C64F3C9
id: REQ-execution-settings-conflict-stops-new-orders
type: req
---
While one of its durations is outside its bounds the gateway starts all the same, takes no new intent for an account with a trading connection and sends no agent's order; cancels, fills, comparisons, kills and the owner's own sale go on, and the gateway reports what was set, what it conflicts with and what is used instead.

## Context

The Deployment ends the old core before it starts the new one, so a core that refused to start would leave nobody to cancel the orders open at the broker, book their fills or carry out a kill.

## Source

> **[D-287]** Every cancellation is still sent, whatever is unavailable (D-248). The owner's own sale (D-271) is sent whenever the ledger and the audit log can record it

docs/DESIGN.md, D-287; that the gateway starts is from the coordinator session's brief, 2026-12-25.