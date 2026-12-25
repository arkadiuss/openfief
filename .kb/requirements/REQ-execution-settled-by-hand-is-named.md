---
title: The approval of a suspended fief names every order and every fill resolved by hand
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-292
  - decision:D-294
semantic_text: An approval that makes a fief active again is refused unless it names every order of the fief's that the owner settled by hand and every kept fill that they said isn't the fief's since the approval before, and no other.
rationale: Neither takes a passkey, so the signature that lets the money be spent again has to cover both. D-279's settling rests on the owner's word in the same way, so it is named too.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:15.348Z'
semantic_inventory:
  - claim_key: CLAIM-EED83155EE09BBBA
    claim_text: An approval that makes a fief active again is refused unless it names every order of the fief's that the owner settled by hand and every kept fill that they said isn't the fief's since the approval before, and no other
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 218
    subjects:
      - execution.named-in-approval
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 90c187ff5e26627976190b7ffd123242a15b3fef53c2ca4cc71f844783ebd633
logic_claims:
  - CLAIM-EED83155EE09BBBA
id: REQ-execution-settled-by-hand-is-named
type: req
---
An approval that makes a fief active again is refused unless it names every order of the fief's that the owner settled by hand and every kept fill that they said isn't the fief's since the approval before, and no other.

## Context

Neither takes a passkey, so the signature that lets the money be spent again has to cover both. D-279's settling rests on the owner's word in the same way, so it is named too.

## Source

> **[D-292]** Settling needs an owner session and no passkey: the fief stays suspended, and the money can be spent again only after the owner's re-approval (D-239), which is signed and names the order settled this way.
>
> **[D-294]** Either answer needs an owner session and no passkey, for the reason D-292 gives: the fief stays suspended until the owner's re-approval, which is signed and lists the fills resolved by hand.

Author decisions D-279, D-280, D-292 and D-294, its first answer, in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.