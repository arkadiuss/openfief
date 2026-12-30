---
title: The pages that change a fief say beforehand what needs an approval, and say every refusal in words
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-244
  - decision:D-265
  - decision:D-270
origin:
  kind: agent
  ref: Author decisions D-236, D-239, D-265 and D-270 in section 4 of docs/DESIGN.md with the screens the author approved and the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T13:58:56.838Z'
semantic_text: The owner proposes, changes, approves again, closes and revokes a fief from pages that only the owner reaches; a page says before the owner sends it what holds at once and what leads to an approval; every wrong field is named at once and what was typed stays; a proposal sent twice makes one fief; a change without an answer is said to be unknown; a drawdown limit is shown beside the fall it has now; a mode that nothing serves is never offered; revoking takes one passkey prompt and closing none; with trading off nothing offers a change; no amount is written to the log.
rationale: The owner decides about money on these pages, so they must know what a click does before they make it, and what became of it after.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fea4d6302ed100a40e27ff994ba5aa448d29aec69ab27a62571dc69b638a1889
semantic_inventory:
  - claim_key: CLAIM-A8799625DB222904
    claim_text: The owner proposes, changes, approves again, closes and revokes a fief from pages that only the owner reaches
    role: descriptive
    status: missing
    span:
      start: 0
      end: 109
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-C343B1CC5989A97C
    claim_text: a page says before the owner sends it what holds at once and what leads to an approval
    role: normative
    status: ontology_gap
    span:
      start: 111
      end: 197
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-57ECFE4CA809C420
    claim_text: every wrong field is named at once and what was typed stays
    role: descriptive
    status: missing
    span:
      start: 199
      end: 258
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-B885568EF7025235
    claim_text: a proposal sent twice makes one fief
    role: descriptive
    status: missing
    span:
      start: 260
      end: 296
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-67A85F960242FE39
    claim_text: a change without an answer is said to be unknown
    role: descriptive
    status: missing
    span:
      start: 298
      end: 346
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-98E4FB7D41D8318D
    claim_text: a drawdown limit is shown beside the fall it has now
    role: descriptive
    status: missing
    span:
      start: 348
      end: 400
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-81BAEBA9340B545C
    claim_text: a mode that nothing serves is never offered
    role: descriptive
    status: missing
    span:
      start: 402
      end: 445
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-0543C4A773223860
    claim_text: revoking takes one passkey prompt and closing none
    role: descriptive
    status: missing
    span:
      start: 447
      end: 497
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-21AB2537485056D9
    claim_text: with trading off nothing offers a change
    role: descriptive
    status: missing
    span:
      start: 499
      end: 539
    subjects:
      - ui.fief_changes
  - claim_key: CLAIM-CF89DC8F6C9C0695
    claim_text: no amount is written to the log
    role: descriptive
    status: missing
    span:
      start: 541
      end: 572
    subjects:
      - ui.fief_changes
logic_claims:
  - CLAIM-A8799625DB222904
  - CLAIM-C343B1CC5989A97C
  - CLAIM-57ECFE4CA809C420
  - CLAIM-B885568EF7025235
  - CLAIM-67A85F960242FE39
  - CLAIM-98E4FB7D41D8318D
  - CLAIM-81BAEBA9340B545C
  - CLAIM-0543C4A773223860
  - CLAIM-21AB2537485056D9
  - CLAIM-CF89DC8F6C9C0695
id: REQ-ui-owner-changes-fiefs
type: req
---
The owner proposes, changes, approves again, closes and revokes a fief from pages that only the owner reaches; a page says before the owner sends it what holds at once and what leads to an approval; every wrong field is named at once and what was typed stays; a proposal sent twice makes one fief; a change without an answer is said to be unknown; a drawdown limit is shown beside the fall it has now; a mode that nothing serves is never offered; revoking takes one passkey prompt and closing none; with trading off nothing offers a change; no amount is written to the log.

## Context

The owner decides about money on these pages, so they must know what a click does before they make it, and what became of it after. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-236, D-239, D-265 and D-270 in section 4 of docs/DESIGN.md with the screens the author approved and the coordinator session's brief on what the owner changes of a fief, 2026-12-27.