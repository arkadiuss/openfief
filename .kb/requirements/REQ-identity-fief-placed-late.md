---
title: A late write of a fief never puts back what a later change ended
status: open
firmness: exploratory
tags:
  - identity
  - agents
  - decision:D-261
semantic_text: A write of a fief to the authorization model must read the fief as it is committed by then, and must read it again after it wrote until nothing changed.
rationale: Writes run after their change, so they may run late, twice or beside each other in several cores. One that carries the change's own data would give an ended agent its fief back.
origin:
  kind: agent
  ref: The security review's finding on placing a fief, 2026-12-24
  recorded_at: '2026-12-25T13:27:47.634Z'
semantic_inventory:
  - claim_key: CLAIM-C7D60D8C3EACDEC8
    claim_text: A write of a fief to the authorization model must read the fief as it is committed by then, and must read it again after it wrote until nothing changed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 151
    subjects:
      - identity.fief_placed_late
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1a4b4b6dd94bdd501423848b2d332c1661b043b7474b9d134e1bca533ad392a3
logic_claims:
  - CLAIM-C7D60D8C3EACDEC8
id: REQ-identity-fief-placed-late
type: req
---
A write of a fief to the authorization model must read the fief as it is committed by then, and must read it again after it wrote until nothing changed.

## Context

Writes run after their change, so they may run late, twice or beside each other in several cores. One that carries the change's own data would give an ended agent its fief back.

## Source

The security review's finding A2-1, relayed by the coordinator session, 2026-12-24, on D-261, docs/DESIGN.md: a placement that took the caller's data put back an agent a later change had ended.