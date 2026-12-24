---
title: An approval's content shows all it holds
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must refuse an approval request whose content holds a control character other than newline and tab, a bidirectional formatting character, a private or unassigned character, a blank other than the space, a mark that covers the character before it, a character that is not visible, or more than 64 blanks, 3 line breaks or 4 combining marks in a row.
rationale: A character that hides or reorders others lets the owner read something else than they sign. An encoding that escapes characters has to refuse them itself, since the core sees only the escape. The second security review of approvals (2026-12-24) found that blanks, overlays and long gaps still passed, and the third that a pile of accents did, which covers the lines around it; the 64 and the 3 are the agent's, and the 4 the review's.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:36:29.358Z'
semantic_inventory:
  - claim_key: CLAIM-168AE2C363EE8558
    claim_text: The core must refuse an approval request whose content holds a control character other than newline and tab, a bidirectional formatting character, a private or unassigned character, a blank other than the space, a mark that covers the character before it, a character that is not visible, or more than 64 blanks, 3 line breaks or 4 combining marks in a row
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 356
    subjects:
      - approval.content_text
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b24c59eaaf563bdc314e38720822e0932c827fba42b2604f189a1c6535cb6736
logic_claims:
  - CLAIM-168AE2C363EE8558
id: REQ-identity-approval-readable-content
type: req
---
The core must refuse an approval request whose content holds a control character other than newline and tab, a bidirectional formatting character, a private or unassigned character, a blank other than the space, a mark that covers the character before it, a character that is not visible, or more than 64 blanks, 3 line breaks or 4 combining marks in a row.

## Context

A character that hides or reorders others lets the owner read something else than they sign. An encoding that escapes characters has to refuse them itself, since the core sees only the escape. The second security review of approvals (2026-12-24) found that blanks, overlays and long gaps still passed, and the third that a pile of accents did, which covers the lines around it; the 64 and the 3 are the agent's, and the 4 the review's.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md, and the coordinator session's briefs, 2026-12-24 (finding 5, N5).