---
title: A table copied from the bond service is read as bond lots, and nothing in it is guessed
status: open
firmness: exploratory
tags:
  - ingest
  - decision:D-315
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:36:52.244Z'
semantic_text: A table copied from the bond service reads the same whether its cells come with tabs, with several spaces or each on a line of its own; the purchase date is worked out from the maturity date and the series; a line that can be read in two ways needs a fix; an order that brought no bonds is skipped with the reason; every line that names no bonds is reported.
rationale: The author pastes what the bond service shows, with its other columns, and a lot read wrong would be booked wrong.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5f8391f6dfe57596c73283120b924f1b9e606bea1e021b12cd4021cd17bf780a
semantic_inventory:
  - claim_key: CLAIM-BB5CEBB7BF8F86E5
    claim_text: A table copied from the bond service reads the same whether its cells come with tabs, with several spaces or each on a line of its own
    role: descriptive
    status: missing
    span:
      start: 0
      end: 134
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-8A6A9A573983A7DD
    claim_text: the purchase date is worked out from the maturity date and the series
    role: descriptive
    status: missing
    span:
      start: 136
      end: 205
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-0DE71AF9E9B6C6A2
    claim_text: a line that can be read in two ways needs a fix
    role: descriptive
    status: missing
    span:
      start: 207
      end: 254
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-0AB060E50E1BCD17
    claim_text: an order that brought no bonds is skipped with the reason
    role: descriptive
    status: missing
    span:
      start: 256
      end: 313
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-57C706CE9D6B7FDC
    claim_text: every line that names no bonds is reported
    role: descriptive
    status: missing
    span:
      start: 315
      end: 357
    subjects:
      - ingest.pasted_bond_table
logic_claims:
  - CLAIM-BB5CEBB7BF8F86E5
  - CLAIM-8A6A9A573983A7DD
  - CLAIM-0DE71AF9E9B6C6A2
  - CLAIM-0AB060E50E1BCD17
  - CLAIM-57C706CE9D6B7FDC
id: REQ-ingest-bond-lot-pasted-table
type: req
---
A table copied from the bond service reads the same whether its cells come with tabs, with several spaces or each on a line of its own; the purchase date is worked out from the maturity date and the series; a line that can be read in two ways needs a fix; an order that brought no bonds is skipped with the reason; every line that names no bonds is reported.

## Context

The author pastes what the bond service shows, with its other columns, and a lot read wrong would be booked wrong. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.