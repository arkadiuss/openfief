---
title: From the owner's session, more for an agent is only asked for and less holds at once
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-244
  - decision:D-250
  - decision:D-265
  - decision:D-270
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T15:57:26.749Z'
semantic_text: Only the owner's session changes a fief through the view plugins; a new fief, a higher lease, a more autonomous mode, looser rules or settings and a re-approval only make a request to approve; a lower mode and tighter rules or settings hold at once and name the owner's session in the audit log; a suspended fief is only made stricter outside its re-approval; rules or settings the owner decided on over others than the ones that hold are refused; a re-approval puts back what the exit-fee reserves lack, and the owner signs it; a lower mode says how many waiting orders it ended; rejecting, closing or revoking a fief ends the requests about it that wait; a refused change names the rule that refused it and why it may pass later, and no amount.
rationale: The owner should never need a passkey to restrain an agent, and nothing should give an agent more without one.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6f166c838c8038cdcbf384373e5968ca3ed5265ef863c3e09765f41efc4102fe
semantic_inventory:
  - claim_key: CLAIM-00A80DB5A619625F
    claim_text: Only the owner's session changes a fief through the view plugins
    role: descriptive
    status: missing
    span:
      start: 0
      end: 64
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-6DACF9E1C39D7CBA
    claim_text: a new fief, a higher lease, a more autonomous mode, looser rules or settings and a re-approval only make a request to approve
    role: descriptive
    status: missing
    span:
      start: 66
      end: 191
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-CA7AA47C2F2922F3
    claim_text: a lower mode and tighter rules or settings hold at once and name the owner's session in the audit log
    role: descriptive
    status: missing
    span:
      start: 193
      end: 294
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-B46E2D4928E24898
    claim_text: a suspended fief is only made stricter outside its re-approval
    role: descriptive
    status: missing
    span:
      start: 296
      end: 358
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-1376A0F1C22AC95C
    claim_text: rules or settings the owner decided on over others than the ones that hold are refused
    role: descriptive
    status: missing
    span:
      start: 360
      end: 446
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-86C21B8D1E9ADF8D
    claim_text: a re-approval puts back what the exit-fee reserves lack, and the owner signs it
    role: descriptive
    status: missing
    span:
      start: 448
      end: 527
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-0AA8BE69625F7901
    claim_text: a lower mode says how many waiting orders it ended
    role: descriptive
    status: missing
    span:
      start: 529
      end: 579
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-6858BAF07EAEBACA
    claim_text: rejecting, closing or revoking a fief ends the requests about it that wait
    role: descriptive
    status: missing
    span:
      start: 581
      end: 655
    subjects:
      - views.fief_changes
  - claim_key: CLAIM-9277D37DDF2A9E70
    claim_text: a refused change names the rule that refused it and why it may pass later, and no amount
    role: descriptive
    status: missing
    span:
      start: 657
      end: 745
    subjects:
      - views.fief_changes
logic_claims:
  - CLAIM-00A80DB5A619625F
  - CLAIM-6DACF9E1C39D7CBA
  - CLAIM-CA7AA47C2F2922F3
  - CLAIM-B46E2D4928E24898
  - CLAIM-1376A0F1C22AC95C
  - CLAIM-86C21B8D1E9ADF8D
  - CLAIM-0AA8BE69625F7901
  - CLAIM-6858BAF07EAEBACA
  - CLAIM-9277D37DDF2A9E70
id: REQ-views-owner-changes-fiefs
type: req
---
Only the owner's session changes a fief through the view plugins; a new fief, a higher lease, a more autonomous mode, looser rules or settings and a re-approval only make a request to approve; a lower mode and tighter rules or settings hold at once and name the owner's session in the audit log; a suspended fief is only made stricter outside its re-approval; rules or settings the owner decided on over others than the ones that hold are refused; a re-approval puts back what the exit-fee reserves lack, and the owner signs it; a lower mode says how many waiting orders it ended; rejecting, closing or revoking a fief ends the requests about it that wait; a refused change names the rule that refused it and why it may pass later, and no amount.

## Context

The owner should never need a passkey to restrain an agent, and nothing should give an agent more without one. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.