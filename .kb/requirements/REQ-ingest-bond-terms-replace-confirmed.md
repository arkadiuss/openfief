---
title: Published terms replace the ones the owner entered only once the owner confirms it
status: open
firmness: exploratory
tags:
  - ingest
  - decision:D-97
  - decision:D-315
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:37:07.622Z'
semantic_text: A bond lot whose terms are left to the connector, alone or on a list, is refused while the published terms differ from those the owner entered for its series, until the owner confirms the replacement; the refusal names each term that differs with both values; equal terms need no confirmation.
rationale: The latest terms of a series win, and that used to happen without a word.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e020741e781375cf688af9f11f36a90d5b46c4f368dc3bd9cfdaf67add604c62
semantic_inventory:
  - claim_key: CLAIM-2E62A407AE6B9F9D
    claim_text: A bond lot whose terms are left to the connector, alone or on a list, is refused while the published terms differ from those the owner entered for its series, until the owner confirms the replacement
    role: descriptive
    status: missing
    span:
      start: 0
      end: 199
    subjects:
      - ingest.bond_terms_replacement
  - claim_key: CLAIM-0E9FF57488A14C74
    claim_text: the refusal names each term that differs with both values
    role: descriptive
    status: missing
    span:
      start: 201
      end: 258
    subjects:
      - ingest.bond_terms_replacement
  - claim_key: CLAIM-300A78660581C7CA
    claim_text: equal terms need no confirmation
    role: descriptive
    status: missing
    span:
      start: 260
      end: 292
    subjects:
      - ingest.bond_terms_replacement
logic_claims:
  - CLAIM-2E62A407AE6B9F9D
  - CLAIM-0E9FF57488A14C74
  - CLAIM-300A78660581C7CA
id: REQ-ingest-bond-terms-replace-confirmed
type: req
---
A bond lot whose terms are left to the connector, alone or on a list, is refused while the published terms differ from those the owner entered for its series, until the owner confirms the replacement; the refusal names each term that differs with both values; equal terms need no confirmation.

## Context

The latest terms of a series win, and that used to happen without a word. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.