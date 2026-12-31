---
title: An approved fief goes back to proposed on a kill, when the passkey that approved it is removed, or when the owner takes their approvals back.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-239#14
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: An approved fief goes back to proposed on a kill, when the passkey that approved it is removed, or when the owner takes their approvals back.
origin:
  kind: import
  ref: design-decisions:D-239#14
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-7564C16B75BBF4C1
    claim_text: An approved fief goes back to proposed on a kill, when the passkey that approved it is removed, or when the owner takes their approvals back
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 140
    subjects:
      - fiefs.approved_back_to_proposed_when_taken_back
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: faa3f835fe8f1111e837ece7475c10f927edb907ce37bdf7f8ff91ceb55bb563
logic_claims:
  - CLAIM-7564C16B75BBF4C1
id: REQ-decision-d239-14-approved-back-to-proposed-when-taken-back
type: req
---
An approved fief goes back to proposed on a kill, when the passkey that approved it is removed, or when the owner takes their approvals back.

## Context

The owner takes one approval back on the fief's page, or all of them by signing out everywhere (D-276). An approval already acted on stands, so an active fief stays active.

## Why this changed

The author extended D-239 after the earlier requirement was imported, so that requirement lacks a part of what the decision now says and the code does.

## Source

> approved --> proposed: a kill, the passkey that approved it is removed, or the approvals are taken back

docs/DESIGN.md, D-239.