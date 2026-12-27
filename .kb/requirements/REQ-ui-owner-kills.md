---
title: The owner kills agents from a page that says what it reaches, and is told plainly what came of it
status: open
firmness: exploratory
tags:
  - ui
  - decision:D-245
  - decision:D-275
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-27T00:17:48.623Z'
semantic_text: The owner opens a kill of one agent, one sleeve or every agent from the Fiefs page, and of its agent from a fief's page; the page says what the kill reaches and that nothing is sold, and opening it stops nothing; one passkey prompt kills; an address that names no scope shows the choice and never a kill of everything; a kill that couldn't be recorded is shown as one that doesn't stand, and one without an answer as unknown; a kill whose number the core can't say is shown as standing only to the session that the core told so; the kills that stand are listed on the Fiefs page; without a passkey for the address, with trading off, or without a trading connection the page says what the owner has to do themselves; a viewer and a demo session get none of the pages.
rationale: The owner kills in a hurry, so the page has to say in few words what stops and what doesn't, and a kill that seems to have worked but didn't would leave agents trading.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8c319f05f6529aa20e511a369f3b3330471976000c4f65129c5fad6b44b64732
semantic_inventory:
  - claim_key: CLAIM-1E2F209DE05C0489
    claim_text: The owner opens a kill of one agent, one sleeve or every agent from the Fiefs page, and of its agent from a fief's page
    role: descriptive
    status: missing
    span:
      start: 0
      end: 119
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-FA6A36FADC99F2D2
    claim_text: the page says what the kill reaches and that nothing is sold, and opening it stops nothing
    role: descriptive
    status: missing
    span:
      start: 121
      end: 211
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-F227218DE75621A2
    claim_text: one passkey prompt kills
    role: descriptive
    status: missing
    span:
      start: 213
      end: 237
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-BD9E871DE3F6D7A2
    claim_text: an address that names no scope shows the choice and never a kill of everything
    role: descriptive
    status: missing
    span:
      start: 239
      end: 317
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-FFB35B04E38B8F4E
    claim_text: a kill that couldn't be recorded is shown as one that doesn't stand, and one without an answer as unknown
    role: descriptive
    status: missing
    span:
      start: 319
      end: 424
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-E55D391EBF7CB565
    claim_text: a kill whose number the core can't say is shown as standing only to the session that the core told so
    role: normative
    status: missing
    span:
      start: 426
      end: 527
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-22F1B7144E51CBF7
    claim_text: the kills that stand are listed on the Fiefs page
    role: descriptive
    status: missing
    span:
      start: 529
      end: 578
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-8046118029162CAC
    claim_text: without a passkey for the address, with trading off, or without a trading connection the page says what the owner has to do themselves
    role: descriptive
    status: missing
    span:
      start: 580
      end: 714
    subjects:
      - ui.owner_kills
  - claim_key: CLAIM-F16A1A0379A39F1B
    claim_text: a viewer and a demo session get none of the pages
    role: descriptive
    status: missing
    span:
      start: 716
      end: 765
    subjects:
      - ui.owner_kills
logic_claims:
  - CLAIM-1E2F209DE05C0489
  - CLAIM-FA6A36FADC99F2D2
  - CLAIM-F227218DE75621A2
  - CLAIM-BD9E871DE3F6D7A2
  - CLAIM-FFB35B04E38B8F4E
  - CLAIM-E55D391EBF7CB565
  - CLAIM-22F1B7144E51CBF7
  - CLAIM-8046118029162CAC
  - CLAIM-F16A1A0379A39F1B
id: REQ-ui-owner-kills
type: req
---
The owner opens a kill of one agent, one sleeve or every agent from the Fiefs page, and of its agent from a fief's page; the page says what the kill reaches and that nothing is sold, and opening it stops nothing; one passkey prompt kills; an address that names no scope shows the choice and never a kill of everything; a kill that couldn't be recorded is shown as one that doesn't stand, and one without an answer as unknown; a kill whose number the core can't say is shown as standing only to the session that the core told so; the kills that stand are listed on the Fiefs page; without a passkey for the address, with trading off, or without a trading connection the page says what the owner has to do themselves; a viewer and a demo session get none of the pages.

## Context

The owner kills in a hurry, so the page has to say in few words what stops and what doesn't, and a kill that seems to have worked but didn't would leave agents trading. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26.