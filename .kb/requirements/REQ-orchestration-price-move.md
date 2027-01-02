---
title: An instrument on a fief's list that moves further than the owner's percentage in a day wakes the fief's agent
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-304
  - decision:D-112
semantic_text: An instrument on an active fief's list whose close of the venue's last completed trading day is further from its previous close than the percentage the owner set, up or down, wakes the fief's agent by a price trigger; a fief whose owner set none has no such wake; a percentage of zero or less, or of 100 or more, is refused; a close stored when the percentage was set or changed wakes nobody; a missing close, a close of zero, closes in two currencies and a disputed close that isn't acknowledged wake nobody; each instrument is told of once a day at most.
rationale: The owner says which moves are worth an agent's time. Prices are end of day, so a move is known after the close.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304, D-260 and D-112, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T06:57:54.000Z'
semantic_inventory:
  - claim_key: CLAIM-9786C5B43C85E2A9
    claim_text: An instrument on an active fief's list whose close of the venue's last completed trading day is further from its previous close than the percentage the owner set, up or down, wakes the fief's agent by a price trigger
    role: descriptive
    status: missing
    span:
      start: 0
      end: 216
    subjects:
      - orchestration.price_move
  - claim_key: CLAIM-AB9073910DA5EB22
    claim_text: a fief whose owner set none has no such wake
    role: descriptive
    status: missing
    span:
      start: 218
      end: 262
    subjects:
      - orchestration.price_move
  - claim_key: CLAIM-9F36BE144257E81A
    claim_text: a percentage of zero or less, or of 100 or more, is refused
    role: descriptive
    status: missing
    span:
      start: 264
      end: 323
    subjects:
      - orchestration.price_move
  - claim_key: CLAIM-7B22E48BCA585C44
    claim_text: a close stored when the percentage was set or changed wakes nobody
    role: normative
    status: ontology_gap
    span:
      start: 325
      end: 391
    subjects:
      - orchestration.price_move
  - claim_key: CLAIM-1B11552635978828
    claim_text: a missing close, a close of zero, closes in two currencies and a disputed close that isn't acknowledged wake nobody
    role: descriptive
    status: missing
    span:
      start: 393
      end: 508
    subjects:
      - orchestration.price_move
  - claim_key: CLAIM-B7257474B0A66E85
    claim_text: each instrument is told of once a day at most
    role: descriptive
    status: missing
    span:
      start: 510
      end: 555
    subjects:
      - orchestration.price_move
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dd9ccc1b5c5636150da7421bc2e7a39cea7c2e9f8b37fcf51f8039a0b8fd5f99
logic_claims:
  - CLAIM-9786C5B43C85E2A9
  - CLAIM-AB9073910DA5EB22
  - CLAIM-9F36BE144257E81A
  - CLAIM-7B22E48BCA585C44
  - CLAIM-1B11552635978828
  - CLAIM-B7257474B0A66E85
id: REQ-orchestration-price-move
type: req
---
An instrument on an active fief's list whose close of the venue's last completed trading day is further from its previous close than the percentage the owner set, up or down, wakes the fief's agent by a price trigger; a fief whose owner set none has no such wake; a percentage of zero or less, or of 100 or more, is refused; a close stored when the percentage was set or changed wakes nobody; a missing close, a close of zero, closes in two currencies and a disputed close that isn't acknowledged wake nobody; each instrument is told of once a day at most.

## Context

The owner says which moves are worth an agent's time. Prices are end of day, so a move is known after the close.

## Source

docs/DESIGN.md, D-304, D-260 and D-112, with the coordinator session's brief on the owner's wake settings, 2027-01-02.