---
title: A fief's page doesn't pass the owner's word for the broker's
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-291
  - decision:D-292
semantic_text: A fief's page must show an order nobody can account for, an order the owner settled and an order placed by hand that the owner cancelled as such, and must say of a fief in manual mode that its account isn't compared with a broker.
rationale: What nobody confirmed may be wrong, and the owner has to see which parts of the budget rest on their own word.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c9e58ddec7b57ab73850466e587c6f42e8d449de34431c7a9cda60295e72fcf5
semantic_inventory:
  - claim_key: CLAIM-00870ADCA6DBF0F9
    claim_text: A fief's page must show an order nobody can account for, an order the owner settled
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 83
    subjects:
      - ui.fief_unconfirmed
  - claim_key: CLAIM-F161FC5BEB1A134D
    claim_text: an order placed by hand that the owner cancelled as such, and must say of a fief in manual mode that its account isn't compared with a broker
    role: normative
    status: ontology_gap
    span:
      start: 88
      end: 229
    subjects:
      - ui.fief_unconfirmed
logic_claims:
  - CLAIM-00870ADCA6DBF0F9
  - CLAIM-F161FC5BEB1A134D
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T04:59:09.639Z'
id: REQ-ui-fief-unconfirmed-said
type: req
---
A fief's page must show an order nobody can account for, an order the owner settled and an order placed by hand that the owner cancelled as such, and must say of a fief in manual mode that its account isn't compared with a broker.

## Context

What nobody confirmed may be wrong, and the owner has to see which parts of the budget rest on their own word. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26