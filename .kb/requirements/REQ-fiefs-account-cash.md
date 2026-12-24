---
title: A fief is approved, approved again after a suspension or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-238
  - decision:D-285
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T10:02:58.211Z'
semantic_text: A fief is approved, approved again after a suspension or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency; what a fief has left to spend is its lease less what its holdings cost and what it lost, with its open reservations counted, and a revoked fief's counts until it is handed over; approvals, reapprovals and raises on one account run one after another, whatever sleeves they are of, and compare the fiefs and the cash of one moment.
rationale: The lease is backed by cash in its own account (D-285), and two approvals at once would otherwise count the same cash.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 20c63a970235e0bbd05b7e3c28f6982ece468ce98aa9fb7c5054aeccce640649
semantic_inventory:
  - claim_key: CLAIM-9E5356F1D9789CC7
    claim_text: A fief is approved, approved again after a suspension or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency
    role: descriptive
    status: missing
    span:
      start: 0
      end: 221
    subjects:
      - fiefs.account_cash
  - claim_key: CLAIM-5AE61016301927C6
    claim_text: what a fief has left to spend is its lease less what its holdings cost and what it lost, with its open reservations counted, and a revoked fief's counts until it is handed over
    role: descriptive
    status: missing
    span:
      start: 223
      end: 399
    subjects:
      - fiefs.account_cash
  - claim_key: CLAIM-7D21442FC053574C
    claim_text: approvals, reapprovals and raises on one account run one after another, whatever sleeves they are of, and compare the fiefs and the cash of one moment
    role: descriptive
    status: missing
    span:
      start: 401
      end: 551
    subjects:
      - fiefs.account_cash
logic_claims:
  - CLAIM-9E5356F1D9789CC7
  - CLAIM-5AE61016301927C6
  - CLAIM-7D21442FC053574C
id: REQ-fiefs-account-cash
type: req
---
A fief is approved, approved again after a suspension or its lease raised only while what the account's fiefs still have to spend in the lease's currency, its own included, stays within the account's cash in that currency; what a fief has left to spend is its lease less what its holdings cost and what it lost, with its open reservations counted, and a revoked fief's counts until it is handed over; approvals, reapprovals and raises on one account run one after another, whatever sleeves they are of, and compare the fiefs and the cash of one moment.

## Context

The lease is backed by cash in its own account (D-285), and two approvals at once would otherwise count the same cash. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.