---
title: The upgrade chains the audit entries already stored, keeps every field and marks them
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
  - decision:D-161
semantic_text: The upgrade to the audit chain must chain the entries already stored in the order of their IDs, change no field of them, and mark each as chained by the upgrade.
rationale: D-161 has every change to stored data ship with a migration of what is stored. The chain can't say anything about what happened to those entries before the upgrade, so they carry a mark and the command counts them.
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:38.025Z'
semantic_inventory:
  - claim_key: CLAIM-E4DF038354B4506E
    claim_text: The upgrade to the audit chain must chain the entries already stored in the order of their IDs, change no field of them, and mark each as chained by the upgrade
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 160
    subjects:
      - audit.chain_upgrade
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4c0d532bde77bfc48766377c1d0ef9bf801aee4d16ad0346b3425b5b4bb8a99b
logic_claims:
  - CLAIM-E4DF038354B4506E
id: REQ-identity-audit-chain-upgrade
type: req
---
The upgrade to the audit chain must chain the entries already stored in the order of their IDs, change no field of them, and mark each as chained by the upgrade.

## Context

D-161 has every change to stored data ship with a migration of what is stored. The chain can't say anything about what happened to those entries before the upgrade, so they carry a mark and the command counts them.

## Source

> Each audit entry carries the hash of the entry before it, and a command verifies the chain.
>
> From the first release on, every change to stored data ships with a migration of what is already stored.

D-250 and D-161, docs/DESIGN.md.