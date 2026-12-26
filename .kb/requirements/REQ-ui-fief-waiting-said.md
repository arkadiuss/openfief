---
title: A fief's page says that nothing waits only when nothing does
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-291
  - decision:D-292
  - decision:D-294
semantic_text: A fief's page must say of every kept fill, held transaction, order without a transaction, booked transaction that the import changed or lost, order nobody can account for, order awaiting approval and unfinished kill that it waits for the owner, and must say that nothing waits only when the core has said so of all of them.
rationale: An owner who reads that nothing waits doesn't look further, and the fief stands still or has fills its budget leaves out.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 88a6529656a288bb4ba44471b7b32e8a9a1d1d5f51e872b6220c0159a77d1188
semantic_inventory:
  - claim_key: CLAIM-1ED078FCBF9A9B33
    claim_text: A fief's page must say of every kept fill, held transaction, order without a transaction, booked transaction that the import changed or lost, order nobody can account for, order awaiting approval
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 195
    subjects:
      - ui.fief_waiting
  - claim_key: CLAIM-46F66DC4ED681039
    claim_text: unfinished kill that it waits for the owner, and must say that nothing waits only when the core has said so of all of them
    role: normative
    status: ontology_gap
    span:
      start: 200
      end: 322
    subjects:
      - ui.fief_waiting
logic_claims:
  - CLAIM-1ED078FCBF9A9B33
  - CLAIM-46F66DC4ED681039
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T06:02:23.315Z'
id: REQ-ui-fief-waiting-said
type: req
---
A fief's page must say of every kept fill, held transaction, order without a transaction, booked transaction that the import changed or lost, order nobody can account for, order awaiting approval and unfinished kill that it waits for the owner, and must say that nothing waits only when the core has said so of all of them.

## Context

An owner who reads that nothing waits doesn't look further, and the fief stands still or has fills its budget leaves out. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26