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
semantic_text: A fief's page must say of every kept fill, held transaction, order without a transaction, booked transaction that the import changed or lost, order nobody can account for, order that may be open at a broker without a trading connection, disputed price, holding of a revoked fief, order awaiting approval and standing kill that it waits for the owner, and must say that nothing waits only when the fief can be read and the core has said so of all of them.
rationale: An owner who reads that nothing waits doesn't look further, and the fief stands still or has fills its budget leaves out.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0eadf1b021b21abf3112e0e88f79913a009c90b231af5e82cdd3496b1a2a4c69
semantic_inventory:
  - claim_key: CLAIM-4626B131D6E108C2
    claim_text: A fief's page must say of every kept fill, held transaction, order without a transaction, booked transaction that the import changed or lost, order nobody can account for, order that may be open at a broker without a trading connection, disputed price, holding of a revoked fief, order awaiting approval
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 303
    subjects:
      - ui.fief_waiting
  - claim_key: CLAIM-61CA92D2FE9C98A6
    claim_text: standing kill that it waits for the owner, and must say that nothing waits only when the fief can be read and the core has said so of all of them
    role: normative
    status: ontology_gap
    span:
      start: 308
      end: 453
    subjects:
      - ui.fief_waiting
logic_claims:
  - CLAIM-4626B131D6E108C2
  - CLAIM-61CA92D2FE9C98A6
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T07:19:15.945Z'
id: REQ-ui-fief-waiting-said
type: req
---
A fief's page must say of every kept fill, held transaction, order without a transaction, booked transaction that the import changed or lost, order nobody can account for, order that may be open at a broker without a trading connection, disputed price, holding of a revoked fief, order awaiting approval and standing kill that it waits for the owner, and must say that nothing waits only when the fief can be read and the core has said so of all of them.

## Context

An owner who reads that nothing waits doesn't look further, and the fief stands still or has fills its budget leaves out. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26