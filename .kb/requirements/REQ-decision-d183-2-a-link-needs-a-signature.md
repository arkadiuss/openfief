---
title: Issuing an enrollment link needs a signature by a passkey the owner already has, bound to that link and its hostname.
status: open
semantic_text: Issuing an enrollment link needs a signature by a passkey the owner already has, bound to that link and its hostname.
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-183#2
origin:
  kind: import
  ref: design-decisions:D-183#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T20:33:34.984Z'
approved_by: author, 2026-12-23
semantic_inventory:
  - claim_key: CLAIM-CEE1B3E7E662AF11
    claim_text: Issuing an enrollment link needs a signature by a passkey the owner already has, bound to that link and its hostname
    role: descriptive
    status: missing
    span:
      start: 0
      end: 116
    subjects:
      - identity.link_signature
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dace1380c3f6fcdb95a0dbbd190edfa18de7b953535ac7e7a84102edad886c29
logic_claims:
  - CLAIM-CEE1B3E7E662AF11
id: REQ-decision-d183-2-a-link-needs-a-signature
type: req
---
Issuing an enrollment link needs a signature by a passkey the owner already has, bound to that link and its hostname.

## Context

The author confirmed on 2026-12-23 that this covers every link a session issues, a viewer's invitation included. The CLI's one-time link is another sentence of the decision.

## Source

> Enrolling an owner passkey and issuing an enrollment link need more, since signing in counts as that check: a signature by a passkey the owner already has, bound to that exact new key, or to that link and its hostname.

docs/DESIGN.md, D-183.