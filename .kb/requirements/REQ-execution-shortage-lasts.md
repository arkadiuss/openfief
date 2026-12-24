---
title: A shortage lasts for as long as a fief lacks anything
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
semantic_text: A shortage of units or cash of a fief is one difference for as long as every comparison finds the fief short of that instrument or currency, whether the amount grows or shrinks, and it suspends the fief once it has lasted; a comparison that finds none ends it.
rationale: A shortage that keeps growing would otherwise start anew each time and never suspend the fief.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, sixth round, after the fifth review and D-293, 2026-12-24
  recorded_at: '2026-12-24T09:00:20.799Z'
semantic_inventory:
  - claim_key: CLAIM-1B88A23AA5ECF560
    claim_text: A shortage of units or cash of a fief is one difference for as long as every comparison finds the fief short of that instrument or currency, whether the amount grows or shrinks, and it suspends the fief once it has lasted
    role: descriptive
    status: missing
    span:
      start: 0
      end: 221
    subjects:
      - execution.shortage
  - claim_key: CLAIM-65C82C686E9ECBB5
    claim_text: a comparison that finds none ends it
    role: descriptive
    status: missing
    span:
      start: 223
      end: 259
    subjects:
      - execution.shortage
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b89d5d8194df895ca748c6d4f19d1a121c05c4289b13f407a5066262adb92742
logic_claims:
  - CLAIM-1B88A23AA5ECF560
  - CLAIM-65C82C686E9ECBB5
id: REQ-execution-shortage-lasts
type: req
---
A shortage of units or cash of a fief is one difference for as long as every comparison finds the fief short of that instrument or currency, whether the amount grows or shrinks, and it suspends the fief once it has lasted; a comparison that finds none ends it.

## Context

A shortage that keeps growing would otherwise start anew each time and never suspend the fief.

## Source

> an unexplained difference suspends every fief it affects

[D-247] in section 4 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-24.