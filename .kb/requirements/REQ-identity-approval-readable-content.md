---
title: An approval's content shows all it holds
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must refuse an approval request whose content holds a control character other than newline and tab, a bidirectional formatting character, or a character that is not visible.
rationale: A character that hides or reorders others lets the owner read something else than they sign. An encoding that escapes characters has to refuse them itself, since the core sees only the escape.
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T19:47:59.282Z'
semantic_inventory:
  - claim_key: CLAIM-5CFDC208DD4E13FF
    claim_text: The core must refuse an approval request whose content holds a control character other than newline and tab, a bidirectional formatting character, or a character that is not visible
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 181
    subjects:
      - approval.content_text
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 17f5b8337981f9011d6f208f98db8b9bc83b3b46c7585d433007ac9e0d522c55
logic_claims:
  - CLAIM-5CFDC208DD4E13FF
id: REQ-identity-approval-readable-content
type: req
---
The core must refuse an approval request whose content holds a control character other than newline and tab, a bidirectional formatting character, or a character that is not visible.

## Context

A character that hides or reorders others lets the owner read something else than they sign. An encoding that escapes characters has to refuse them itself, since the core sees only the escape.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.