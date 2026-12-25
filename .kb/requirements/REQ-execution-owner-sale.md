---
title: The owner's confirmed sale is stored for each fief whole or not at all, and once for each approval
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-266
  - decision:D-271
  - decision:D-276
semantic_text: The owner's sale of a fief stores its sale intents, their reservations and the owner's approval in one transaction or stores nothing; the same approval sells once for each fief, and again returns the sales it made; a holding whose price can't be told is returned for the owner to price and holds back no other; an approval that sold nothing isn't used; a sale is refused when the fief holds something no quote was asked for, when its quotes are more than ten seconds old, when the fees can't be read or while the audit log takes no entry; a kill, the fief's mode and a missing reconciliation don't stop it.
rationale: 'The owner presses once and has to know what was sold: a second sale of the same units, or a holding left out unseen, would be worse than a refusal.'
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-276 and D-282 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T07:04:42.000Z'
semantic_inventory:
  - claim_key: CLAIM-18E7093C63447C75
    claim_text: The owner's sale of a fief stores its sale intents, their reservations and the owner's approval in one transaction or stores nothing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 132
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-58E165AB7C6F24D6
    claim_text: the same approval sells once for each fief, and again returns the sales it made
    role: descriptive
    status: missing
    span:
      start: 134
      end: 213
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-C997ED02C5EF1881
    claim_text: a holding whose price can't be told is returned for the owner to price and holds back no other
    role: normative
    status: missing
    span:
      start: 215
      end: 309
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-016C5FC6DE69E976
    claim_text: an approval that sold nothing isn't used
    role: descriptive
    status: missing
    span:
      start: 311
      end: 351
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-F0CE037394CFFE5B
    claim_text: a sale is refused when the fief holds something no quote was asked for, when its quotes are more than ten seconds old, when the fees can't be read or while the audit log takes no entry
    role: normative
    status: ontology_gap
    span:
      start: 353
      end: 537
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-380C95A35CCC82F8
    claim_text: a kill, the fief's mode and a missing reconciliation don't stop it
    role: descriptive
    status: missing
    span:
      start: 539
      end: 605
    subjects:
      - execution.owner_sale
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 824749b74574ef488f21a95b53774effae8632ec59acbe7539bf82943e926ac9
logic_claims:
  - CLAIM-18E7093C63447C75
  - CLAIM-58E165AB7C6F24D6
  - CLAIM-C997ED02C5EF1881
  - CLAIM-016C5FC6DE69E976
  - CLAIM-F0CE037394CFFE5B
  - CLAIM-380C95A35CCC82F8
id: REQ-execution-owner-sale
type: req
---
The owner's sale of a fief stores its sale intents, their reservations and the owner's approval in one transaction or stores nothing; the same approval sells once for each fief, and again returns the sales it made; a holding whose price can't be told is returned for the owner to price and holds back no other; an approval that sold nothing isn't used; a sale is refused when the fief holds something no quote was asked for, when its quotes are more than ten seconds old, when the fees can't be read or while the audit log takes no entry; a kill, the fief's mode and a missing reconciliation don't stop it.

## Context

The owner presses once and has to know what was sold: a second sale of the same units, or a holding left out unseen, would be worse than a refusal.

## Source

Author decisions D-245, D-246, D-266, D-271, D-276 and D-282 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25.