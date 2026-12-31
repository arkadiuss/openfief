---
title: The fiefs' pages say why a fief is suspended, its budget, terms, thesis, orders with the deciding rules, and history, and to the owner what waits for them
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-239
  - decision:D-242
  - decision:D-249
  - decision:D-297
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:28:13.804Z'
semantic_text: The fiefs' pages say why a fief is suspended, its budget, terms, thesis, orders with the deciding rules, and history, and to the owner what waits for them; they read without JavaScript, change nothing by being opened, and show the agent's text in a frame with a sign for each hidden character.
rationale: The owner has to see what an agent does with their money, and an agent's text must not pass for OpenFief's own.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bfb338056b19fe5a563ce1da8dee6e047042b994d102279da96706f13453b718
semantic_inventory:
  - claim_key: CLAIM-7FA9D54BF884C776
    claim_text: The fiefs' pages say why a fief is suspended, its budget, terms, thesis, orders with the deciding rules, and history, and to the owner what waits for them
    role: descriptive
    status: missing
    span:
      start: 0
      end: 154
    subjects:
      - ui.fief_pages
  - claim_key: CLAIM-466A818409DFC9E7
    claim_text: they read without JavaScript, change nothing by being opened, and show the agent's text in a frame with a sign for each hidden character
    role: descriptive
    status: missing
    span:
      start: 156
      end: 292
    subjects:
      - ui.fief_pages
logic_claims:
  - CLAIM-7FA9D54BF884C776
  - CLAIM-466A818409DFC9E7
id: REQ-ui-fief-pages-read-only
type: req
---
The fiefs' pages say why a fief is suspended, its budget, terms, thesis, orders with the deciding rules, and history, and to the owner what waits for them; they read without JavaScript, change nothing by being opened, and show the agent's text in a frame with a sign for each hidden character.

## Context

What a reader's pages leave out is REQ-ui-fief-reader-pages. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31.