---
title: A fief has ten orders before the owner at most
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The core must put at most ten orders of one fief before the owner at once, must ask about its next one once one of those is decided, the oldest first, and must not let an order that it can't ask about keep the ones after it from being asked about.
rationale: The requests of a kind are limited over all agents, so without a limit of its own one fief could keep every other fief's orders from being asked about. Ten is the agent's choice.
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:21:02.380Z'
semantic_inventory:
  - claim_key: CLAIM-960FC85E169E1A99
    claim_text: The core must put at most ten orders of one fief before the owner at once, must ask about its next one once one of those is decided, the oldest first
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 149
    subjects:
      - execution.orders_asked
  - claim_key: CLAIM-89764359086DF608
    claim_text: must not let an order that it can't ask about keep the ones after it from being asked about
    role: normative
    status: missing
    span:
      start: 155
      end: 246
    subjects:
      - execution.orders_asked
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4ff029e1971485218d0a93fde1ddb98ed0aea7d722528d14591658dd08ea11b4
logic_claims:
  - CLAIM-960FC85E169E1A99
  - CLAIM-89764359086DF608
id: REQ-execution-orders-asked-bounded
type: req
---
The core must put at most ten orders of one fief before the owner at once, must ask about its next one once one of those is decided, the oldest first, and must not let an order that it can't ask about keep the ones after it from being asked about.

## Context

The requests of a kind are limited over all agents, so without a limit of its own one fief could keep every other fief's orders from being asked about. Ten is the agent's choice.

## Source

> One fief can block every other fief's order requests
>
> add a limit per fief below the total

Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25; D-244.