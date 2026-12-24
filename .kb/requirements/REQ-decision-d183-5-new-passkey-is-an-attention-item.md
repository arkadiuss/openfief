---
title: Every new passkey is announced to the owner outside the page that added it, as an attention item.
status: open
semantic_text: Every new passkey is announced to the owner outside the page that added it, as an attention item.
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-183#5
origin:
  kind: import
  ref: design-decisions:D-183#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T20:33:46.341Z'
approved_by: author, 2026-12-23
semantic_inventory:
  - claim_key: CLAIM-DF00A71A83A36246
    claim_text: Every new passkey is announced to the owner outside the page that added it, as an attention item
    role: descriptive
    status: missing
    span:
      start: 0
      end: 96
    subjects:
      - identity.new_passkey_announcement
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 09023f4f217dcb43ef016a55e303e1f434c899cc4961ccb64fb22c6fce6b8ac0
logic_claims:
  - CLAIM-DF00A71A83A36246
id: REQ-decision-d183-5-new-passkey-is-an-attention-item
type: req
---
Every new passkey is announced to the owner outside the page that added it, as an attention item.

## Context

Built for the owner's passkeys, as the coordinator's brief for it says: every new owner passkey, whatever way it came. A viewer's new passkey is in the audit log and the Access page, and raises no item; whether the sentence means those too is for the author to say.

## Source

> Every new passkey is announced to the owner outside the page that added it: as an attention item (D-130), and by notification once notifications exist.

docs/DESIGN.md, D-183.