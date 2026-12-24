---
title: An approval's content is ASCII unless its kind says otherwise
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must refuse an approval request whose content holds a character other than printable ASCII, newline and tab, unless its kind's rules allow every script.
rationale: The second security review of approvals (2026-12-24) found that letters written from right to left turn the digits beside them around, and other alphabets have letters that look alike. Orders and leases are codes and numbers and need neither.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:41:05.487Z'
semantic_inventory:
  - claim_key: CLAIM-A11741AA260C6ABB
    claim_text: The core must refuse an approval request whose content holds a character other than printable ASCII, newline and tab, unless its kind's rules allow every script
    role: exception
    status: missing
    span:
      start: 0
      end: 160
    subjects:
      - approval.content_letters
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a50441ffd8064eab66aefb4ea69c1f1460a1cfd8638e077f4e1903f32e92af37
logic_claims:
  - CLAIM-A11741AA260C6ABB
id: REQ-identity-approval-content-ascii
type: req
---
The core must refuse an approval request whose content holds a character other than printable ASCII, newline and tab, unless its kind's rules allow every script.

## Context

The second security review of approvals (2026-12-24) found that letters written from right to left turn the digits beside them around, and other alphabets have letters that look alike. Orders and leases are codes and numbers and need neither.

## Source

> For 5, strict character sets per kind plus the refusals suggested.

Coordinator session's brief, 2026-12-24, after the second security review (finding 5).