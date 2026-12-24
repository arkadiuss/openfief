---
title: A fief is approved or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-238
  - decision:D-285
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T08:57:54.943Z'
semantic_text: A fief is approved or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency; what a fief has left to spend is its lease less what its holdings cost and what it lost, with its open reservations counted; approvals and raises on one account run one after another, whatever sleeves they are of, and compare the fiefs and the cash of one moment.
rationale: The lease is backed by cash in its own account (D-285), and two approvals at once would otherwise count the same cash.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 94ca7f2ff475efcace421e21b1e106c2d251a8fae804f08eda70bb8632dcd30d
semantic_inventory:
  - claim_key: CLAIM-985ADF787CD4B459
    claim_text: A fief is approved or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency
    role: descriptive
    status: missing
    span:
      start: 0
      end: 186
    subjects:
      - fiefs.account_cash
  - claim_key: CLAIM-9C267233EE12D9B5
    claim_text: what a fief has left to spend is its lease less what its holdings cost and what it lost, with its open reservations counted
    role: descriptive
    status: missing
    span:
      start: 188
      end: 311
    subjects:
      - fiefs.account_cash
  - claim_key: CLAIM-CA271CF39C17CCC1
    claim_text: approvals and raises on one account run one after another, whatever sleeves they are of, and compare the fiefs and the cash of one moment
    role: descriptive
    status: missing
    span:
      start: 313
      end: 450
    subjects:
      - fiefs.account_cash
logic_claims:
  - CLAIM-985ADF787CD4B459
  - CLAIM-9C267233EE12D9B5
  - CLAIM-CA271CF39C17CCC1
id: REQ-fiefs-account-cash
type: req
---
A fief is approved or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency; what a fief has left to spend is its lease less what its holdings cost and what it lost, with its open reservations counted; approvals and raises on one account run one after another, whatever sleeves they are of, and compare the fiefs and the cash of one moment.

## Context

The lease is backed by cash in its own account (D-285), and two approvals at once would otherwise count the same cash. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.