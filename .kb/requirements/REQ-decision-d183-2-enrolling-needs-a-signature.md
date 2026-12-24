---
title: Enrolling an owner passkey needs a signature by a passkey the owner already has, bound to that exact new key.
status: open
semantic_text: Enrolling an owner passkey needs a signature by a passkey the owner already has, bound to that exact new key.
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-183#2
origin:
  kind: import
  ref: design-decisions:D-183#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T20:33:31.263Z'
approved_by: author, 2026-12-23
semantic_inventory:
  - claim_key: CLAIM-14A81271A46ADD4A
    claim_text: Enrolling an owner passkey needs a signature by a passkey the owner already has, bound to that exact new key
    role: descriptive
    status: missing
    span:
      start: 0
      end: 108
    subjects:
      - identity.new_key_signature
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b0a7f5f6311fb5ed1d5306b5e92f53d064a62818d237430ce9bb811333c31ea
logic_claims:
  - CLAIM-14A81271A46ADD4A
id: REQ-decision-d183-2-enrolling-needs-a-signature
type: req
---
Enrolling an owner passkey needs a signature by a passkey the owner already has, bound to that exact new key.

## Context

Signing in counts as a passkey check, so a check is too little. The first passkey and recovery come from the CLI's link, which is another sentence of the decision.

## Source

> Enrolling an owner passkey and issuing an enrollment link need more, since signing in counts as that check: a signature by a passkey the owner already has, bound to that exact new key, or to that link and its hostname.

docs/DESIGN.md, D-183.