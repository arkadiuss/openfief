---
title: A sale of what fiefs hold needs the owner's signature of exactly it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-271
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-30T13:33:03.183Z'
rationale: A sale moves the owner's money at the broker, so neither a stolen session nor a signature given for something else may start one.
semantic_text: The owner's passkey signs the percentage and each holding of the sale with its fief, instrument, units and pricing, the owner session, the origin, the expiry and a random nonce; a signature of another sale, session or origin, one of a kill or a revoke, one used before or expired, and one by a passkey removed meanwhile sell nothing; what is sold is what was asked for when the signature began; a viewer and a demo session can't begin a sale; no part of a signature is written to a log.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4248b89b0c557f25ab6925542efd66a0d19ba7ab8749563adac5bb3d575c62ff
semantic_inventory:
  - claim_key: CLAIM-1C9A56307B3799D4
    claim_text: The owner's passkey signs the percentage and each holding of the sale with its fief, instrument, units and pricing, the owner session, the origin, the expiry and a random nonce
    role: descriptive
    status: missing
    span:
      start: 0
      end: 176
    subjects:
      - identity.sale_signature
  - claim_key: CLAIM-980D48DC69933F66
    claim_text: a signature of another sale, session or origin, one of a kill or a revoke, one used before or expired, and one by a passkey removed meanwhile sell nothing
    role: normative
    status: ontology_gap
    span:
      start: 178
      end: 332
    subjects:
      - identity.sale_signature
  - claim_key: CLAIM-715D6E1E898CB0F0
    claim_text: what is sold is what was asked for when the signature began
    role: normative
    status: ontology_gap
    span:
      start: 334
      end: 393
    subjects:
      - identity.sale_signature
  - claim_key: CLAIM-89A933EF98D96D46
    claim_text: a viewer and a demo session can't begin a sale
    role: normative
    status: missing
    span:
      start: 395
      end: 441
    subjects:
      - identity.sale_signature
  - claim_key: CLAIM-452AFC4940F6020F
    claim_text: no part of a signature is written to a log
    role: descriptive
    status: missing
    span:
      start: 443
      end: 485
    subjects:
      - identity.sale_signature
logic_claims:
  - CLAIM-1C9A56307B3799D4
  - CLAIM-980D48DC69933F66
  - CLAIM-715D6E1E898CB0F0
  - CLAIM-89A933EF98D96D46
  - CLAIM-452AFC4940F6020F
id: REQ-identity-sale-signature
type: req
---
The owner's passkey signs the percentage and each holding of the sale with its fief, instrument, units and pricing, the owner session, the origin, the expiry and a random nonce; a signature of another sale, session or origin, one of a kill or a revoke, one used before or expired, and one by a passkey removed meanwhile sell nothing; what is sold is what was asked for when the signature began; a viewer and a demo session can't begin a sale; no part of a signature is written to a log.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30.