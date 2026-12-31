---
title: An account without data says how its data arrives and offers the one step that brings it
status: open
firmness: exploratory
tags:
  - ui
  - decision:D-314
  - decision:D-317
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T16:42:31.056Z'
semantic_text: 'The page of an account that was never valued and has no transaction says how its data arrives and offers the owner the one step that brings it: entering lots, uploading a statement, starting a sync, or connecting a connector; a first sync''s time is named only while it is known; a read session sees only that there is no data; the account''s entry action sits in its head on every tab.'
rationale: On the author's first install an account without data said nothing useful, and bonds could be added only on a tab nobody pointed to.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e6b4f3a0f7f7831df8cfda861f0de9c586dc909285c49b4dfccfe62ad6ed029
semantic_inventory:
  - claim_key: CLAIM-B3ACD6D4A361E848
    claim_text: 'The page of an account that was never valued and has no transaction says how its data arrives and offers the owner the one step that brings it: entering lots, uploading a statement, starting a sync, or connecting a connector'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 224
    subjects:
      - ui.empty_account
  - claim_key: CLAIM-2F7BF047C8F1BA0D
    claim_text: a first sync's time is named only while it is known
    role: descriptive
    status: missing
    span:
      start: 226
      end: 277
    subjects:
      - ui.empty_account
  - claim_key: CLAIM-0340E055E0C3E7C6
    claim_text: a read session sees only that there is no data
    role: descriptive
    status: missing
    span:
      start: 279
      end: 325
    subjects:
      - ui.empty_account
  - claim_key: CLAIM-23CF4C3381EFF872
    claim_text: the account's entry action sits in its head on every tab
    role: descriptive
    status: missing
    span:
      start: 327
      end: 383
    subjects:
      - ui.empty_account
logic_claims:
  - CLAIM-B3ACD6D4A361E848
  - CLAIM-2F7BF047C8F1BA0D
  - CLAIM-0340E055E0C3E7C6
  - CLAIM-23CF4C3381EFF872
id: REQ-ui-empty-account-first-step
type: req
---
The page of an account that was never valued and has no transaction says how its data arrives and offers the owner the one step that brings it: entering lots, uploading a statement, starting a sync, or connecting a connector; a first sync's time is named only while it is known; a read session sees only that there is no data; the account's entry action sits in its head on every tab.

## Context

On the author's first install an account without data said nothing useful, and bonds could be added only on a tab nobody pointed to. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.