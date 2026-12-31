---
title: Many bond lots are shown as a table and booked only once the owner confirms it
status: open
firmness: exploratory
tags:
  - ui
  - decision:D-315
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:35.655Z'
semantic_text: The owner enters many bond lots as a list, one a line, and sees them as a table before anything is booked; a line that can't be booked is named by its number with the reason, and the page then offers nothing to confirm; a lot entered before is pointed out, and the button that confirms names how many lots it changes; the confirmation carries what the table said it replaces; the address after a list of more than five lots names none of them; a read session sees no list.
rationale: The owner copies these from their statement, so a slip must be seen before it is in the ledger.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 52d4a9cfa2d7c8f706f4dc920307bfcb7c34f17cf0a4b89566bd874a48a12cf4
semantic_inventory:
  - claim_key: CLAIM-ADBFD57858A98A46
    claim_text: The owner enters many bond lots as a list, one a line, and sees them as a table before anything is booked
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 105
    subjects:
      - ui.bond_lot_list
  - claim_key: CLAIM-B8545E72033BB49F
    claim_text: a line that can't be booked is named by its number with the reason, and the page then offers nothing to confirm
    role: normative
    status: missing
    span:
      start: 107
      end: 218
    subjects:
      - ui.bond_lot_list
  - claim_key: CLAIM-1D65C73678D9B385
    claim_text: a lot entered before is pointed out, and the button that confirms names how many lots it changes
    role: normative
    status: ontology_gap
    span:
      start: 220
      end: 316
    subjects:
      - ui.bond_lot_list
  - claim_key: CLAIM-FAAE34E45C4FD6F9
    claim_text: the confirmation carries what the table said it replaces
    role: descriptive
    status: missing
    span:
      start: 318
      end: 374
    subjects:
      - ui.bond_lot_list
  - claim_key: CLAIM-64F1CD38768825A2
    claim_text: the address after a list of more than five lots names none of them
    role: descriptive
    status: missing
    span:
      start: 376
      end: 442
    subjects:
      - ui.bond_lot_list
  - claim_key: CLAIM-D393CDEC03F74B06
    claim_text: a read session sees no list
    role: descriptive
    status: missing
    span:
      start: 444
      end: 471
    subjects:
      - ui.bond_lot_list
logic_claims:
  - CLAIM-ADBFD57858A98A46
  - CLAIM-B8545E72033BB49F
  - CLAIM-1D65C73678D9B385
  - CLAIM-FAAE34E45C4FD6F9
  - CLAIM-64F1CD38768825A2
  - CLAIM-D393CDEC03F74B06
id: REQ-ui-bond-lot-list
type: req
---
The owner enters many bond lots as a list, one a line, and sees them as a table before anything is booked; a line that can't be booked is named by its number with the reason, and the page then offers nothing to confirm; a lot entered before is pointed out, and the button that confirms names how many lots it changes; the confirmation carries what the table said it replaces; the address after a list of more than five lots names none of them; a read session sees no list.

## Context

The owner copies these from their statement, so a slip must be seen before it is in the ledger, and what they hold has no place in the logs of a proxy. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31.