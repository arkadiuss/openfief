---
title: A running revaluation keeps nothing of a deleted account
status: open
firmness: default
tags:
  - valuation
origin:
  kind: agent
  ref: Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session
  recorded_at: '2026-12-29T23:32:13.668Z'
rationale: A revaluation reads the log, and stores its rows later; a deletion in between was undone by them.
semantic_text: A revaluation that runs while its account is deleted must leave no valuation, status or pending revaluation of that account behind.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a70f1f61246bcf6aac84382adba814efa04681651af9b4611c1f0eb25885ca79
semantic_inventory:
  - claim_key: CLAIM-F778F0B4A8DD8E10
    claim_text: A revaluation that runs while its account is deleted must leave no valuation, status or pending revaluation of that account behind
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 130
    subjects:
      - valuation.deleted_account_rows
logic_claims:
  - CLAIM-F778F0B4A8DD8E10
id: REQ-valuation-nothing-kept-of-deleted-account
type: req
---
A revaluation that runs while its account is deleted must leave no valuation, status or pending revaluation of that account behind.

## Context

The job asks the ledger after each round, since the ledger deletes an account before the valuation schema forgets it.

## Source

Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session.