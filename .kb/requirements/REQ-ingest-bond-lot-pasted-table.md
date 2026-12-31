---
title: A table copied from the bond service is read as lots, and nothing in it is guessed
status: open
firmness: exploratory
tags:
  - ingest
  - decision:D-315
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:28.855Z'
semantic_text: A table copied from the bond service reads the same whether its cells come with tabs, with several spaces or each on a line of its own; the purchase date is worked out from the maturity date and the series; a line that can be read in two ways needs a fix; a number whose dot may group thousands can be read in two ways; an amount of money is never read as a number of bonds; a row whose text before the series names an order is an order whatever numbers it has; an order that brought no bonds is skipped with the reason; every line that names no bonds is reported.
rationale: The author pastes what the bond service shows, with its other columns, and a lot read wrong would be booked wrong.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 69301c09b806e613096ccd0c0c0d413812e8fa651f2d1c20d464facb17b79fd1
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
  - claim_key: CLAIM-12A269E57E930EC9
    claim_text: a number whose dot may group thousands can be read in two ways
    role: descriptive
    status: missing
    span:
      start: 256
      end: 318
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-6DFB37E62417C05A
    claim_text: an amount of money is never read as a number of bonds
    role: descriptive
    status: missing
    span:
      start: 320
      end: 373
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-2C6A59D2A2683AFF
    claim_text: a row whose text before the series names an order is an order whatever numbers it has
    role: normative
    status: ontology_gap
    span:
      start: 375
      end: 460
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-0AB060E50E1BCD17
    claim_text: an order that brought no bonds is skipped with the reason
    role: descriptive
    status: missing
    span:
      start: 462
      end: 519
    subjects:
      - ingest.pasted_bond_table
  - claim_key: CLAIM-57C706CE9D6B7FDC
    claim_text: every line that names no bonds is reported
    role: descriptive
    status: missing
    span:
      start: 521
      end: 563
    subjects:
      - ingest.pasted_bond_table
logic_claims:
  - CLAIM-BB5CEBB7BF8F86E5
  - CLAIM-8A6A9A573983A7DD
  - CLAIM-0DE71AF9E9B6C6A2
  - CLAIM-12A269E57E930EC9
  - CLAIM-6DFB37E62417C05A
  - CLAIM-2C6A59D2A2683AFF
  - CLAIM-0AB060E50E1BCD17
  - CLAIM-57C706CE9D6B7FDC
id: REQ-ingest-bond-lot-pasted-table
type: req
---
A table copied from the bond service reads the same whether its cells come with tabs, with several spaces or each on a line of its own; the purchase date is worked out from the maturity date and the series; a line that can be read in two ways needs a fix; a number whose dot may group thousands can be read in two ways; an amount of money is never read as a number of bonds; a row whose text before the series names an order is an order whatever numbers it has; an order that brought no bonds is skipped with the reason; every line that names no bonds is reported.

## Context

The owner compares the table with their own, and a number read wrong but marked ready is easily missed. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31.