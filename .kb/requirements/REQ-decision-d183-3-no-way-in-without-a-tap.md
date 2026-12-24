---
title: Neither a stolen session nor a compromised page can add a way in without the owner's tap.
status: open
semantic_text: Neither a stolen session nor a compromised page can add a way in without the owner's tap.
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-183#3
origin:
  kind: import
  ref: design-decisions:D-183#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T20:33:38.455Z'
approved_by: author, 2026-12-23
semantic_inventory:
  - claim_key: CLAIM-509ADA95F343F623
    claim_text: Neither a stolen session nor a compromised page can add a way in without the owner's tap
    role: descriptive
    status: missing
    span:
      start: 0
      end: 88
    subjects:
      - identity.way_in_needs_a_tap
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b7f6bd19e97367fe0b61e80a6d99881607430699404008841c1f0bf7c033b522
logic_claims:
  - CLAIM-509ADA95F343F623
id: REQ-decision-d183-3-no-way-in-without-a-tap
type: req
---
Neither a stolen session nor a compromised page can add a way in without the owner's tap.

## Context

It says without a tap: a page that deceives the owner into one tap can still add one key or one link, since the device's prompt names only the site (docs/concepts/identity.md).

## Source

> Neither a stolen session nor a compromised page can then add a way in without the owner's tap.

docs/DESIGN.md, D-183.