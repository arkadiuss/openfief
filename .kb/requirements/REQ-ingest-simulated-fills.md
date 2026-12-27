---
title: The simulated broker's fills reach the ledger through an import
status: open
firmness: exploratory
tags:
  - ingest
  - demo
  - decision:D-300
  - decision:D-18
semantic_text: A core that trades at the simulated broker must import every fill of the broker's account into the ledger at its start and every hour, each as one buy or sale under its execution ID and with its fee. Importing a fill again must change nothing. A statement with a fill that can't be read must be refused whole.
rationale: D-300 has the fills reach the portfolio as any institution's transactions do, so that the demo's net worth counts what its agent bought.
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
semantic_inventory:
  - claim_key: CLAIM-E46418D666F95023
    claim_text: A core that trades at the simulated broker must import every fill of the broker's account into the ledger at its start and every hour, each as one buy or sale under its execution ID and with its fee
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 198
    subjects:
      - ingest.simulated_fills
  - claim_key: CLAIM-EBA4DEFE26F854BD
    claim_text: Importing a fill again must change nothing
    role: normative
    status: ontology_gap
    span:
      start: 200
      end: 242
    subjects:
      - ingest.simulated_fills
  - claim_key: CLAIM-134B1C9E2E83D554
    claim_text: A statement with a fill that can't be read must be refused whole
    role: normative
    status: missing
    span:
      start: 244
      end: 308
    subjects:
      - ingest.simulated_fills
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c5bf221bdc7177d6234f620dcfd598edfdde8d043810002c0074bf0b3c26ed5a
logic_claims:
  - CLAIM-E46418D666F95023
  - CLAIM-EBA4DEFE26F854BD
  - CLAIM-134B1C9E2E83D554
id: REQ-ingest-simulated-fills
type: req
---
A core that trades at the simulated broker must import every fill of the broker's account into the ledger at its start and every hour, each as one buy or sale under its execution ID and with its fee. Importing a fill again must change nothing. A statement with a fill that can't be read must be refused whole.

## Context

D-300 has the fills reach the portfolio as any institution's transactions do, so that the demo's net worth counts what its agent bought.

## Source

Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27.