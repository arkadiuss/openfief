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
semantic_text: Why a fief's approval was voided is stored with it until it leaves proposed, and named by the event of the voiding; the approvals that a removed passkey signed are voided in the transaction of its removal for the fiefs its caller names that are not yet active, and one that cannot be read is named and holds up none.
rationale: The owner has to see why a fief they approved is proposed again (D-239), and a fief that can't be read must not keep a passkey from being removed (D-276).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c392fe2a5d588d229b3d3322f9cdde27d32545eda26a0da11348a3d0abe656cf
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
  - claim_key: CLAIM-678E5B59C0544B98
    claim_text: the approvals that a removed passkey signed are voided in the transaction of its removal for the fiefs its caller names that are not yet active, and one that cannot be read is named and holds up none
    role: normative
    status: ontology_gap
    span:
      start: 116
      end: 315
    subjects:
      - fiefs.stored_voiding
logic_claims:
  - CLAIM-5A5ADB3EC334AB4A
  - CLAIM-678E5B59C0544B98
id: REQ-fiefs-voided-approval-stored
type: req
---
Why a fief's approval was voided is stored with it until it leaves proposed, and named by the event of the voiding; the approvals that a removed passkey signed are voided in the transaction of its removal for the fiefs its caller names that are not yet active, and one that cannot be read is named and holds up none.

## Context

The owner has to see why a fief they approved is proposed again (D-239), and a fief that can't be read must not keep a passkey from being removed (D-276). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.