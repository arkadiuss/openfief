---
title: A fill counts once in its account whether the gateway booked it, an import brought it or both
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-280
  - decision:D-290
  - decision:D-300
semantic_text: On an account with a trading connection, a trade in the ledger and a booked fill must count once when the trade's own ID is the fill's execution ID and its units are the fill's; the ledger's trade counts then, with whatever fee the ledger has. Every question about the account's cash must fail while its ledger has a trade under an ID that no booked fill has, a second trade under one, or other units than the fill booked under it.
rationale: An import brings the broker's fills to the portfolio (D-300), and counting them beside the booked ones would show money that isn't there. Guessing from days and amounts could take two trades for one. A reading of D-247, D-280, D-290 and D-300, for the author to confirm.
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
semantic_inventory:
  - claim_key: CLAIM-1CF10148F99B1485
    claim_text: On an account with a trading connection, a trade in the ledger and a booked fill must count once when the trade's own ID is the fill's execution ID and its units are the fill's
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 176
    subjects:
      - core.imported_fills
  - claim_key: CLAIM-D6BF417D8ADEFD16
    claim_text: the ledger's trade counts then, with whatever fee the ledger has
    role: descriptive
    status: missing
    span:
      start: 178
      end: 242
    subjects:
      - core.imported_fills
  - claim_key: CLAIM-00EE527A2EB616AB
    claim_text: Every question about the account's cash must fail while its ledger has a trade under an ID that no booked fill has, a second trade under one, or other units than the fill booked under it
    role: normative
    status: ontology_gap
    span:
      start: 244
      end: 430
    subjects:
      - core.imported_fills
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4c66c6f59d8f757efd3e8b0a472a1f3c403e6e88c7f5ae80ae298c49404d3e54
logic_claims:
  - CLAIM-1CF10148F99B1485
  - CLAIM-D6BF417D8ADEFD16
  - CLAIM-00EE527A2EB616AB
id: REQ-core-imported-fill-counts-once
type: req
---
On an account with a trading connection, a trade in the ledger and a booked fill must count once when the trade's own ID is the fill's execution ID and its units are the fill's; the ledger's trade counts then, with whatever fee the ledger has. Every question about the account's cash must fail while its ledger has a trade under an ID that no booked fill has, a second trade under one, or other units than the fill booked under it.

## Context

An import brings the broker's fills to the portfolio (D-300), and counting them beside the booked ones would show money that isn't there. Guessing from days and amounts could take two trades for one. A reading of D-247, D-280, D-290 and D-300, for the author to confirm.

## Source

Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27.