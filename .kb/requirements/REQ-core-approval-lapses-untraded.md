---
title: Lapsed approvals are closed with trading off too
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
semantic_text: A core with trading off must close each fief approved seven days ago or longer that never became active, as one that trades does; one that can't be closed must keep no other open, and the owner is told that its lease is still taken.
rationale: 'A lease that nothing gives back would keep the sleeve''s cash from every other fief until trading is switched on, though closing trades nothing. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-212 and D-239 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on approvals that lapse while trading is off, 2026-12-26
  recorded_at: '2026-12-26T15:06:00.000Z'
semantic_inventory:
  - claim_key: CLAIM-5B4A466684C824F9
    claim_text: A core with trading off must close each fief approved seven days ago or longer that never became active, as one that trades does
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 128
    subjects:
      - core.lapsing_untraded
  - claim_key: CLAIM-70578C53D18CF5EA
    claim_text: one that can't be closed must keep no other open, and the owner is told that its lease is still taken
    role: normative
    status: missing
    span:
      start: 130
      end: 231
    subjects:
      - core.lapsing_untraded
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6633f31cf2c64ecd20ed72766ae12d83081c1a9094ff86a63552cc7381ca817b
logic_claims:
  - CLAIM-5B4A466684C824F9
  - CLAIM-70578C53D18CF5EA
id: REQ-core-approval-lapses-untraded
type: req
---
A core with trading off must close each fief approved seven days ago or longer that never became active, as one that trades does; one that can't be closed must keep no other open, and the owner is told that its lease is still taken.

## Context

A lease that nothing gives back would keep the sleeve's cash from every other fief until trading is switched on, though closing trades nothing. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-212 and D-239 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on approvals that lapse while trading is off, 2026-12-26.