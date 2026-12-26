---
title: Why a fief's approval was voided is stored with it until it leaves proposed, and named by the event of the voiding
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-161
  - decision:D-239
  - decision:D-276
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:36.989Z'
semantic_text: Why a fief's approval was voided is stored with it until it leaves proposed, and named by the event of the voiding; the approvals that a removed passkey signed are voided for the fiefs the caller names that are not yet active, in the caller's transaction if it has one, and one that cannot be read is named and holds up none.
rationale: The owner has to see why a fief they approved is proposed again (D-239), and a fief that can't be read must not keep a passkey from being removed (D-276).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 08421ce5f934cf02be9cb5ae653a558387c3b849b8f0826d7c4d3e95febad355
semantic_inventory:
  - claim_key: CLAIM-5A5ADB3EC334AB4A
    claim_text: Why a fief's approval was voided is stored with it until it leaves proposed, and named by the event of the voiding
    role: descriptive
    status: missing
    span:
      start: 0
      end: 114
    subjects:
      - fiefs.stored_voiding
  - claim_key: CLAIM-D9986B3B9EFEE95B
    claim_text: the approvals that a removed passkey signed are voided for the fiefs the caller names that are not yet active, in the caller's transaction if it has one
    role: normative
    status: ontology_gap
    span:
      start: 116
      end: 268
    subjects:
      - fiefs.stored_voiding
  - claim_key: CLAIM-94EBDA5F6021270E
    claim_text: one that cannot be read is named and holds up none
    role: normative
    status: missing
    span:
      start: 274
      end: 324
    subjects:
      - fiefs.stored_voiding
logic_claims:
  - CLAIM-5A5ADB3EC334AB4A
  - CLAIM-D9986B3B9EFEE95B
  - CLAIM-94EBDA5F6021270E
id: REQ-fiefs-voided-approval-stored
type: req
---
Why a fief's approval was voided is stored with it until it leaves proposed, and named by the event of the voiding; the approvals that a removed passkey signed are voided for the fiefs the caller names that are not yet active, in the caller's transaction if it has one, and one that cannot be read is named and holds up none.

## Context

The owner has to see why a fief they approved is proposed again (D-239), and a fief that can't be read must not keep a passkey from being removed (D-276). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.