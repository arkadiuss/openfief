---
title: Adding an account starts from where its data comes from
status: open
firmness: exploratory
tags:
  - ui
  - decision:D-314
  - decision:D-317
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:06:02.484Z'
semantic_text: The form that adds an account starts with one choice for each institution an installed connector may book for, and one for none yet; the choice sets the account's connector instance and institution; a picked broker account wins over it; after creating the account the owner lands on the entry its data needs; a connector that brings only market data or exchange rates is no choice.
rationale: The form asked for an institution ID and a connector instance, which nobody new to OpenFief knows.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ae76ccb4b3d8eb3eaa6b57cefedc4162f2919aa802423aa47ac1d86a058d9373
semantic_inventory:
  - claim_key: CLAIM-F90DB18B42ED95C9
    claim_text: The form that adds an account starts with one choice for each institution an installed connector may book for, and one for none yet
    role: descriptive
    status: missing
    span:
      start: 0
      end: 131
    subjects:
      - ui.account_source
  - claim_key: CLAIM-0987AA1605B49C17
    claim_text: the choice sets the account's connector instance and institution
    role: descriptive
    status: missing
    span:
      start: 133
      end: 197
    subjects:
      - ui.account_source
  - claim_key: CLAIM-A7AC5C3C1228FAFA
    claim_text: a picked broker account wins over it
    role: descriptive
    status: missing
    span:
      start: 199
      end: 235
    subjects:
      - ui.account_source
  - claim_key: CLAIM-FBC04A9F100E4947
    claim_text: after creating the account the owner lands on the entry its data needs
    role: descriptive
    status: missing
    span:
      start: 237
      end: 307
    subjects:
      - ui.account_source
  - claim_key: CLAIM-E649B8D214984FB7
    claim_text: a connector that brings only market data or exchange rates is no choice
    role: descriptive
    status: missing
    span:
      start: 309
      end: 380
    subjects:
      - ui.account_source
logic_claims:
  - CLAIM-F90DB18B42ED95C9
  - CLAIM-0987AA1605B49C17
  - CLAIM-A7AC5C3C1228FAFA
  - CLAIM-FBC04A9F100E4947
  - CLAIM-E649B8D214984FB7
id: REQ-ui-account-source
type: req
---
The form that adds an account starts with one choice for each institution an installed connector may book for, and one for none yet; the choice sets the account's connector instance and institution; a picked broker account wins over it; after creating the account the owner lands on the entry its data needs; a connector that brings only market data or exchange rates is no choice.

## Context

The form asked for an institution ID and a connector instance, which nobody new to OpenFief knows. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.