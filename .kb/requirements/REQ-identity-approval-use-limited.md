---
title: A transaction that uses an approval has a time limit
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: The database must end a transaction that uses an approval once it sat idle or in one statement for half a minute, or for less when its kind says so.
rationale: The third security review of approvals (2026-12-24) found that a context that runs SET CONSTRAINTS ALL IMMEDIATE and then hangs keeps the passkey locked, and with it the owner's removal of it. The contract forbids that statement, and this bounds what a context that runs it anyway can hold up. The half minute is the agent's choice.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T05:39:39.296Z'
semantic_inventory:
  - claim_key: CLAIM-D1C510464E1EDB29
    claim_text: The database must end a transaction that uses an approval once it sat idle or in one statement for half a minute, or for less when its kind says so
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 147
    subjects:
      - identity.approval_use_limit
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a56002365629b3e582c1f3063df5e1c14adbb2c421c8ec09a59d31c93afc39b6
logic_claims:
  - CLAIM-D1C510464E1EDB29
id: REQ-identity-approval-use-limited
type: req
---
The database must end a transaction that uses an approval once it sat idle or in one statement for half a minute, or for less when its kind says so.

## Context

The third security review of approvals (2026-12-24) found that a context that runs SET CONSTRAINTS ALL IMMEDIATE and then hangs keeps the passkey locked, and with it the owner's removal of it. The contract forbids that statement, and this bounds what a context that runs it anyway can hold up. The half minute is the agent's choice.

## Source

> Any transaction that uses an approval gets a database time limit

Coordinator session's brief, 2026-12-24, after the third security review (N1).