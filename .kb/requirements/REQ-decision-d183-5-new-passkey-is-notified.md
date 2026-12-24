---
title: Every new passkey is announced to the owner by notification once notifications exist.
status: open
semantic_text: Every new passkey is announced to the owner by notification once notifications exist.
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-183#5
origin:
  kind: import
  ref: design-decisions:D-183#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T20:33:50.924Z'
approved_by: author, 2026-12-23
semantic_inventory:
  - claim_key: CLAIM-0700C78B4A54FC86
    claim_text: Every new passkey is announced to the owner by notification once notifications exist
    role: descriptive
    status: missing
    span:
      start: 0
      end: 84
    subjects:
      - identity.new_passkey_notification
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 306e78078296ffdae9c2a2ef01bb8a2317c6c41b5d6259b7080f043f41000c29
logic_claims:
  - CLAIM-0700C78B4A54FC86
id: REQ-decision-d183-5-new-passkey-is-notified
type: req
---
Every new passkey is announced to the owner by notification once notifications exist.

## Context

Not built: OpenFief has no notifications yet.

## Source

> Every new passkey is announced to the owner outside the page that added it: as an attention item (D-130), and by notification once notifications exist.

docs/DESIGN.md, D-183.