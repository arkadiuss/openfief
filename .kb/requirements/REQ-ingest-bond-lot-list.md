---
title: A list of bond lots is booked whole as one import batch, or not at all
status: open
firmness: exploratory
tags:
  - ingest
  - decision:D-315
  - decision:D-98
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:36:16.049Z'
semantic_text: A list of bond lots is booked as one import batch in one transaction with one entry in the audit log; one line that breaks a rule, or names a series and day named above, keeps the whole list out; the same list sent twice books nothing twice; only a session that may change the account can have a list read or booked.
rationale: Half a list in the ledger would leave the owner to find out which half.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b2599656dae6820d40fd37b81cb42a6985e190cdfec4204462eafe97345aaf6b
semantic_inventory:
  - claim_key: CLAIM-F7F1759D1E0452E2
    claim_text: A list of bond lots is booked as one import batch in one transaction with one entry in the audit log
    role: descriptive
    status: missing
    span:
      start: 0
      end: 100
    subjects:
      - ingest.bond_lot_list
  - claim_key: CLAIM-E5094718417F3560
    claim_text: one line that breaks a rule, or names a series and day named above, keeps the whole list out
    role: descriptive
    status: missing
    span:
      start: 102
      end: 194
    subjects:
      - ingest.bond_lot_list
  - claim_key: CLAIM-AA1CC5C5C0D7B8C5
    claim_text: the same list sent twice books nothing twice
    role: descriptive
    status: missing
    span:
      start: 196
      end: 240
    subjects:
      - ingest.bond_lot_list
  - claim_key: CLAIM-28453E863B3BB65B
    claim_text: only a session that may change the account can have a list read or booked
    role: normative
    status: missing
    span:
      start: 242
      end: 315
    subjects:
      - ingest.bond_lot_list
logic_claims:
  - CLAIM-F7F1759D1E0452E2
  - CLAIM-E5094718417F3560
  - CLAIM-AA1CC5C5C0D7B8C5
  - CLAIM-28453E863B3BB65B
id: REQ-ingest-bond-lot-list
type: req
---
A list of bond lots is booked as one import batch in one transaction with one entry in the audit log; one line that breaks a rule, or names a series and day named above, keeps the whole list out; the same list sent twice books nothing twice; only a session that may change the account can have a list read or booked.

## Context

Half a list in the ledger would leave the owner to find out which half. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.