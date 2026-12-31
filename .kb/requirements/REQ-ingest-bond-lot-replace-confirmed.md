---
title: A bond lot replaces an entered one only once the owner confirms it
status: open
firmness: exploratory
tags:
  - ingest
  - decision:D-315
  - decision:D-98
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:22.353Z'
semantic_text: A list of bond lots, and a single lot entered in the built-in UI, that would replace a lot the account has of the same series and purchase date is refused until the owner confirms the replacement; the refusal names both numbers of bonds; the same lot again needs no confirmation; a confirmation covers only the lots and the terms the owner was asked about as they were then; what an entry replaces is decided in the transaction that books it while no other entry of lots can be booked.
rationale: Two purchases on one day are one lot here, so a second one entered as its own would silently take the place of the first.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2ad0740215923bcb5f2cd1a60b0dc4a640551993933070efbe7008fdc143932a
semantic_inventory:
  - claim_key: CLAIM-068EF8E4B9A8565B
    claim_text: A list of bond lots, and a single lot entered in the built-in UI, that would replace a lot the account has of the same series and purchase date is refused until the owner confirms the replacement
    role: descriptive
    status: missing
    span:
      start: 0
      end: 195
    subjects:
      - ingest.bond_lot_replacement
  - claim_key: CLAIM-588A3C2A2E345003
    claim_text: the refusal names both numbers of bonds
    role: descriptive
    status: missing
    span:
      start: 197
      end: 236
    subjects:
      - ingest.bond_lot_replacement
  - claim_key: CLAIM-A2E6227A25FB55A7
    claim_text: the same lot again needs no confirmation
    role: descriptive
    status: missing
    span:
      start: 238
      end: 278
    subjects:
      - ingest.bond_lot_replacement
  - claim_key: CLAIM-808345CCD9564D1B
    claim_text: a confirmation covers only the lots and the terms the owner was asked about as they were then
    role: descriptive
    status: missing
    span:
      start: 280
      end: 373
    subjects:
      - ingest.bond_lot_replacement
  - claim_key: CLAIM-2ECF4212FE8B3DA6
    claim_text: what an entry replaces is decided in the transaction that books it while no other entry of lots can be booked
    role: descriptive
    status: missing
    span:
      start: 375
      end: 484
    subjects:
      - ingest.bond_lot_replacement
logic_claims:
  - CLAIM-068EF8E4B9A8565B
  - CLAIM-588A3C2A2E345003
  - CLAIM-A2E6227A25FB55A7
  - CLAIM-808345CCD9564D1B
  - CLAIM-2ECF4212FE8B3DA6
id: REQ-ingest-bond-lot-replace-confirmed
type: req
---
A list of bond lots, and a single lot entered in the built-in UI, that would replace a lot the account has of the same series and purchase date is refused until the owner confirms the replacement; the refusal names both numbers of bonds; the same lot again needs no confirmation; a confirmation covers only the lots and the terms the owner was asked about as they were then; what an entry replaces is decided in the transaction that books it while no other entry of lots can be booked.

## Context

Two purchases on one day are one lot here, so a second one entered as its own would silently take the place of the first, and so would a lot entered after the owner was asked. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31.