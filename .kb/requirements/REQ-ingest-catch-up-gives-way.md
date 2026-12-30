---
title: An instance that is catching up must end its row of syncs, staying due, when another instance is due and every sync worker is busy.
status: open
firmness: exploratory
tags:
  - connectors
semantic_text: An instance that is catching up must end its row of syncs, staying due, when another instance is due and every sync worker is busy.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. With one worker by default (D-189), a slow connector would hold back every other one for ten syncs.'
origin:
  kind: agent
  ref: The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-29T23:50:46.000Z'
semantic_inventory:
  - claim_key: CLAIM-DBCBC4E98268CEA7
    claim_text: An instance that is catching up must end its row of syncs, staying due, when another instance is due and every sync worker is busy
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 130
    subjects:
      - ingest.catch_up_gives_way
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 043ca7c01b3c83d94cedf1115937438f9947eef28f1ce52e23712a6acac86128
logic_claims:
  - CLAIM-DBCBC4E98268CEA7
id: REQ-ingest-catch-up-gives-way
type: req
---
An instance that is catching up must end its row of syncs, staying due, when another instance is due and every sync worker is busy.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. With one worker by default (D-189), a slow connector would hold back every other one for ten syncs.

## Source

The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md.