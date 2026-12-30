---
title: The fiefs' pages say why a fief is suspended, what waits for the owner, its budget, terms, thesis, orders with the deciding rules, and history
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-239
  - decision:D-242
  - decision:D-249
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-30T13:59:00.452Z'
semantic_text: The fiefs' pages say why a fief is suspended, what waits for the owner, its budget, terms, thesis, orders with the deciding rules, and history; they read without JavaScript, change nothing by being opened, and show the agent's text in a frame with a sign for each hidden character.
rationale: The owner has to see what an agent does with their money, and an agent's text must not pass for OpenFief's own.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 68afa2e3a8a24ba6ffde02d1e5720872b1111ddefa09b79450ef1871edf77496
semantic_inventory:
  - claim_key: CLAIM-3E3855550B65349B
    claim_text: The fiefs' pages say why a fief is suspended, what waits for the owner, its budget, terms, thesis, orders with the deciding rules, and history
    role: descriptive
    status: missing
    span:
      start: 0
      end: 142
    subjects:
      - ui.fief_pages
  - claim_key: CLAIM-466A818409DFC9E7
    claim_text: they read without JavaScript, change nothing by being opened, and show the agent's text in a frame with a sign for each hidden character
    role: descriptive
    status: missing
    span:
      start: 144
      end: 280
    subjects:
      - ui.fief_pages
logic_claims:
  - CLAIM-3E3855550B65349B
  - CLAIM-466A818409DFC9E7
id: REQ-ui-fief-pages-read-only
type: req
---
The fiefs' pages say why a fief is suspended, what waits for the owner, its budget, terms, thesis, orders with the deciding rules, and history; they read without JavaScript, change nothing by being opened, and show the agent's text in a frame with a sign for each hidden character.

## Context

The owner has to see what an agent does with their money, and an agent's text must not pass for OpenFief's own. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24.