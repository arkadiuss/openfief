---
title: The money behind a lease is told from the ledger and the booked fills, and not at all when a trade could count twice
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-238
  - decision:D-280
  - decision:D-285
semantic_text: The cash of an account with a trading connection is what its ledger has until today and what every booked fill changed that the ledger doesn't have; the cash of any other account is what its ledger has until today; a trade in the ledger of an account with a trading connection that no booked fill has the execution ID of, or a booked fill on an account without one, makes every question about the account fail; the cash of a sleeve is that of its accounts and what the holdings of its fiefs there cost while their leases are out; only a sleeve whose role is offensive has accounts to lease from; a fief on an account without a trading connection has no fee schedule.
rationale: A lease above the real cash would let agents spend money that isn't there, and one counted against a sleeve's cash after the buys would count them twice. A reading of D-238 and D-285, for the author to confirm.
origin:
  kind: agent
  ref: Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T08:48:42.000Z'
semantic_inventory:
  - claim_key: CLAIM-CAE43CCA81FD3C6F
    claim_text: The cash of an account with a trading connection is what its ledger has until today and what every booked fill changed that the ledger doesn't have
    role: descriptive
    status: missing
    span:
      start: 0
      end: 147
    subjects:
      - core.fief_account_money
  - claim_key: CLAIM-AA821669B0E50FB4
    claim_text: the cash of any other account is what its ledger has until today
    role: descriptive
    status: missing
    span:
      start: 149
      end: 213
    subjects:
      - core.fief_account_money
  - claim_key: CLAIM-4561AF563349B7CF
    claim_text: a trade in the ledger of an account with a trading connection that no booked fill has the execution ID of, or a booked fill on an account without one, makes every question about the account fail
    role: descriptive
    status: missing
    span:
      start: 215
      end: 409
    subjects:
      - core.fief_account_money
  - claim_key: CLAIM-A6AD9CF4048D09C0
    claim_text: the cash of a sleeve is that of its accounts and what the holdings of its fiefs there cost while their leases are out
    role: descriptive
    status: missing
    span:
      start: 411
      end: 528
    subjects:
      - core.fief_account_money
  - claim_key: CLAIM-3C1C1B197B2B0508
    claim_text: only a sleeve whose role is offensive has accounts to lease from
    role: descriptive
    status: missing
    span:
      start: 530
      end: 594
    subjects:
      - core.fief_account_money
  - claim_key: CLAIM-ED241E7ECE075939
    claim_text: a fief on an account without a trading connection has no fee schedule
    role: descriptive
    status: missing
    span:
      start: 596
      end: 665
    subjects:
      - core.fief_account_money
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 56bdfb54441591c33e58e40cf36cf9dbaf3beeb741dca1475d5a22d0845e7873
logic_claims:
  - CLAIM-CAE43CCA81FD3C6F
  - CLAIM-AA821669B0E50FB4
  - CLAIM-4561AF563349B7CF
  - CLAIM-A6AD9CF4048D09C0
  - CLAIM-3C1C1B197B2B0508
  - CLAIM-ED241E7ECE075939
id: REQ-core-fief-account-money
type: req
---
The cash of an account with a trading connection is what its ledger has until today and what every booked fill changed that the ledger doesn't have; the cash of any other account is what its ledger has until today; a trade in the ledger of an account with a trading connection that no booked fill has the execution ID of, or a booked fill on an account without one, makes every question about the account fail; the cash of a sleeve is that of its accounts and what the holdings of its fiefs there cost while their leases are out; only a sleeve whose role is offensive has accounts to lease from; a fief on an account without a trading connection has no fee schedule.

## Context

A lease above the real cash would let agents spend money that isn't there, and one counted against a sleeve's cash after the buys would count them twice. A reading of D-238 and D-285, for the author to confirm.

## Source

Author decisions D-238, D-247, D-280, D-281, D-285, D-290 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's seed run, 2026-12-27.