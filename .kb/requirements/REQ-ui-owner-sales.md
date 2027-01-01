---
title: The owner sells what a suspended or revoked fief holds from its page
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-246
  - decision:D-271
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-31T13:45:40.074Z'
rationale: The owner sells to get out, so the page has to say what is sold, at least for what, and what stayed unsold.
semantic_text: The owner opens the sale of what a fief holds from the page of a suspended or revoked fief on whose account it can be made, from the page of a finished kill and from the attention items about a suspended fief and an unsold sale; the page shows each holding's units, its latest price with its age and the lowest price it would sell at, 3 percent below unless the owner gives another percentage, and says that the percentage and the units are signed and not the prices; opening the page sells nothing and one passkey prompt sells; afterwards the page says what came of each fief and shows what is left at the same percentage, and a sale without an answer is shown as unknown; with trading off, for an active fief, without a passkey for the address, on an account that has no trading connection now while no order is placed by hand, or for more holdings than one sale takes it offers no sale and says why; a sale that stays open until the owner cancels it, since nobody can tell when its market closes, is said to before the signature and after it; a cancel that the core refuses for good says why, and only one the core goes on with is said to be unconfirmed; the page of a fief lists the owner's open sales, and the owner cancels one there without a passkey; a viewer and a demo session get none of the pages.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d2eeba457f100e4ff3ba20b86f1567767b16f7bfc34d3d21f67f226b11e4d9f6
semantic_inventory:
  - claim_key: CLAIM-335215D7C5CDF8BD
    claim_text: The owner opens the sale of what a fief holds from the page of a suspended or revoked fief on whose account it can be made, from the page of a finished kill and from the attention items about a suspended fief and an unsold sale
    role: descriptive
    status: missing
    span:
      start: 0
      end: 227
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-555FC601BCB66A04
    claim_text: the page shows each holding's units, its latest price with its age and the lowest price it would sell at, 3 percent below unless the owner gives another percentage, and says that the percentage and the units are signed and not the prices
    role: exception
    status: ontology_gap
    span:
      start: 229
      end: 466
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-88998B2970F2966D
    claim_text: opening the page sells nothing and one passkey prompt sells
    role: descriptive
    status: missing
    span:
      start: 468
      end: 527
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-EFC056DE71DDD1AF
    claim_text: afterwards the page says what came of each fief and shows what is left at the same percentage, and a sale without an answer is shown as unknown
    role: descriptive
    status: missing
    span:
      start: 529
      end: 672
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-D9B4F5E68AA6E483
    claim_text: with trading off, for an active fief, without a passkey for the address, on an account that has no trading connection now while no order is placed by hand, or for more holdings than one sale takes it offers no sale and says why
    role: descriptive
    status: missing
    span:
      start: 674
      end: 901
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-A0B023F9766BC125
    claim_text: a sale that stays open until the owner cancels it, since nobody can tell when its market closes, is said to before the signature and after it
    role: normative
    status: ontology_gap
    span:
      start: 903
      end: 1044
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-4BBA9C2981A5F559
    claim_text: a cancel that the core refuses for good says why, and only one the core goes on with is said to be unconfirmed
    role: descriptive
    status: missing
    span:
      start: 1046
      end: 1156
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-F4B702AAFEAB597F
    claim_text: the page of a fief lists the owner's open sales, and the owner cancels one there without a passkey
    role: descriptive
    status: missing
    span:
      start: 1158
      end: 1256
    subjects:
      - ui.owner_sales
  - claim_key: CLAIM-F16A1A0379A39F1B
    claim_text: a viewer and a demo session get none of the pages
    role: descriptive
    status: missing
    span:
      start: 1258
      end: 1307
    subjects:
      - ui.owner_sales
logic_claims:
  - CLAIM-335215D7C5CDF8BD
  - CLAIM-555FC601BCB66A04
  - CLAIM-88998B2970F2966D
  - CLAIM-EFC056DE71DDD1AF
  - CLAIM-D9B4F5E68AA6E483
  - CLAIM-A0B023F9766BC125
  - CLAIM-4BBA9C2981A5F559
  - CLAIM-F4B702AAFEAB597F
  - CLAIM-F16A1A0379A39F1B
id: REQ-ui-owner-sales
type: req
---
The owner opens the sale of what a fief holds from the page of a suspended or revoked fief on whose account it can be made, from the page of a finished kill and from the attention items about a suspended fief and an unsold sale; the page shows each holding's units, its latest price with its age and the lowest price it would sell at, 3 percent below unless the owner gives another percentage, and says that the percentage and the units are signed and not the prices; opening the page sells nothing and one passkey prompt sells; afterwards the page says what came of each fief and shows what is left at the same percentage, and a sale without an answer is shown as unknown; with trading off, for an active fief, without a passkey for the address, on an account that has no trading connection now while no order is placed by hand, or for more holdings than one sale takes it offers no sale and says why; a sale that stays open until the owner cancels it, since nobody can tell when its market closes, is said to before the signature and after it; a cancel that the core refuses for good says why, and only one the core goes on with is said to be unconfirmed; the page of a fief lists the owner's open sales, and the owner cancels one there without a passkey; a viewer and a demo session get none of the pages.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30.