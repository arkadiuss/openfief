---
title: No change of the agents' trading without its audit entry
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-250
semantic_text: The core makes no change of a fief, an intent, an order, a fill or a kill whose audit entry it cannot queue in the transaction of the change.
rationale: An entry written afterwards could be lost with the process, and one written before could tell of a change that never was.
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:54:19.269Z'
semantic_inventory:
  - claim_key: CLAIM-D15376536C999D6F
    claim_text: The core makes no change of a fief, an intent, an order, a fill or a kill whose audit entry it cannot queue in the transaction of the change
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 140
    subjects:
      - core.change_audited_with_it
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f006972e8c401779a255d68764395d1e329a66e541cf18138a3caa0f4c59c418
logic_claims:
  - CLAIM-D15376536C999D6F
id: REQ-core-trading-audit-with-the-change
type: req
---
The core makes no change of a fief, an intent, an order, a fill or a kill whose audit entry it cannot queue in the transaction of the change.

## Context

An entry written afterwards could be lost with the process, and one written before could tell of a change that never was.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID with the thesis version and, where known, the model behind it; amounts stay in the records the entries name.

docs/DESIGN.md, section 4, D-250