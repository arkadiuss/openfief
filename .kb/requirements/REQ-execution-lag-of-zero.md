---
title: A stated lag of 0 is read as one second
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-286
semantic_text: A broker connection that states a lag of 0 is given a lag of one second, and that is no conflict of settings.
rationale: It says that the broker's lists are never behind, which is no mistake, and stopping new intents for it would help nobody.
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:50.054Z'
semantic_inventory:
  - claim_key: CLAIM-FF9F71463B35ED8E
    claim_text: A broker connection that states a lag of 0 is given a lag of one second, and that is no conflict of settings
    role: descriptive
    status: missing
    span:
      start: 0
      end: 108
    subjects:
      - execution.stated_lag_of_zero
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3d8acd317f788721f8691956445ac688c72cc1bb23ba1ef0e40baa778f539747
logic_claims:
  - CLAIM-FF9F71463B35ED8E
id: REQ-execution-lag-of-zero
type: req
---
A broker connection that states a lag of 0 is given a lag of one second, and that is no conflict of settings.

## Context

It says that the broker's lists are never behind, which is no mistake, and stopping new intents for it would help nobody.

## Source

> **[D-286]** Two of the gateway's durations are promises to the owner, each with a default the owner can change in settings

docs/DESIGN.md, D-286, with the coordinator session's findings of 2026-12-25.