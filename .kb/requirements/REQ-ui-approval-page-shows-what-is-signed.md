---
title: A request's page shows all that is signed
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - decision:D-244
semantic_text: The page of an approval request must show the exact content that is signed, in words and with its hash, and must state what approving does before the button that approves it.
rationale: D-244 binds the signature to the hash of the exact change. The digest the page was served with goes to the core unchanged, so a page that shows something else is refused before the passkey's prompt.
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:21.510Z'
semantic_inventory:
  - claim_key: CLAIM-5CB130F2F3FBBFB7
    claim_text: The page of an approval request must show the exact content that is signed, in words
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 84
    subjects:
      - ui.request_page_contents
  - claim_key: CLAIM-1F15575759A9F78E
    claim_text: with its hash, and must state what approving does before the button that approves it
    role: normative
    status: ontology_gap
    span:
      start: 89
      end: 173
    subjects:
      - ui.request_page_contents
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e0a79e219f3e22a4553a0703f8b38e5d73c22d33c5a3d6c391865723e2d5174e
logic_claims:
  - CLAIM-5CB130F2F3FBBFB7
  - CLAIM-1F15575759A9F78E
id: REQ-ui-approval-page-shows-what-is-signed
type: req
---
The page of an approval request must show the exact content that is signed, in words and with its hash, and must state what approving does before the button that approves it.

## Context

D-244 binds the signature to the hash of the exact change. The digest the page was served with goes to the core unchanged, so a page that shows something else is refused before the passkey's prompt.

## Source

> a detail page that shows the exact content that is signed, in words and with its hash, and the approve (passkey) and deny actions. What an approval does must be stated before the owner signs.

Coordinator session's brief for the approvals page, 2026-12-24.