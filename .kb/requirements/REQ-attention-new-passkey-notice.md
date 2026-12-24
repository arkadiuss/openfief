---
title: The attention item of a new owner passkey must name it, its host, when and how it was added, stay when the passkey is removed until the owner settles it, be read only in the owner's own sessions, and be acknowledged or resolved only from a session signed in with a passkey older than the new one, when the owner has one.
status: open
semantic_text: The attention item of a new owner passkey must name it, its host, when and how it was added, stay when the passkey is removed until the owner settles it, be read only in the owner's own sessions, and be acknowledged or resolved only from a session signed in with a passkey older than the new one, when the owner has one.
firmness: exploratory
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:34:01.875Z'
semantic_inventory:
  - claim_key: CLAIM-7279C4D55250BE45
    claim_text: The attention item of a new owner passkey must name it, its host, when and how it was added, stay when the passkey is removed until the owner settles it, be read only in the owner's own sessions, and be acknowledged or resolved only from a session signed in with a passkey older than the new one, when the owner has one
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 319
    subjects:
      - attention.new_passkey_notice
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ef86b2f09a0de2a22e26a0a6342f2e6edec20f2d898e6b1b2654d65e815de9d0
logic_claims:
  - CLAIM-7279C4D55250BE45
id: REQ-attention-new-passkey-notice
type: req
---
The attention item of a new owner passkey must name it, its host, when and how it was added, stay when the passkey is removed until the owner settles it, be read only in the owner's own sessions, and be acknowledged or resolved only from a session signed in with a passkey older than the new one, when the owner has one.

## Context

Someone who added a passkey of their own could otherwise clear its notice with it, or with another they add after it. When the new passkey is the owner's only one, its session may settle it.

## Source

> Every new passkey is announced to the owner outside the page that added it: as an attention item (D-130), and by notification once notifications exist.

docs/DESIGN.md, D-183 and D-130, with the coordinator's brief.