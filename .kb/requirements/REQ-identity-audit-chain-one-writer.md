---
title: Writers at once append to one audit chain, and a change's entries are chained last
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
semantic_text: Writers of audit entries must take turns across every core and command, so that no two entries follow the same one, and the table must refuse a second entry after the same one; the entries of a change must be chained at the end of its transaction, in the transaction itself.
rationale: Two writers that read the same newest entry would fork the chain. A transaction-scoped advisory lock makes them take turns, held from the read to the commit. Chaining a change's entries last keeps that short and keeps the lock out of deadlocks with the change's own locks. The cost, measured 2026-12-23, is in docs/concepts/identity.md.
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:34.452Z'
semantic_inventory:
  - claim_key: CLAIM-5CF26CA71403D89A
    claim_text: Writers of audit entries must take turns across every core and command, so that no two entries follow the same one, and the table must refuse a second entry after the same one
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 175
    subjects:
      - audit.chain_writers
  - claim_key: CLAIM-F7C74A163EFADCF5
    claim_text: the entries of a change must be chained at the end of its transaction, in the transaction itself
    role: normative
    status: ontology_gap
    span:
      start: 177
      end: 273
    subjects:
      - audit.chain_writers
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5fdc7436d270f1708927e4abc9fb0da6633301f9f6f8a85bb0d48f42f358a919
logic_claims:
  - CLAIM-5CF26CA71403D89A
  - CLAIM-F7C74A163EFADCF5
id: REQ-identity-audit-chain-one-writer
type: req
---
Writers of audit entries must take turns across every core and command, so that no two entries follow the same one, and the table must refuse a second entry after the same one; the entries of a change must be chained at the end of its transaction, in the transaction itself.

## Context

Two writers that read the same newest entry would fork the chain. A transaction-scoped advisory lock makes them take turns, held from the read to the commit. Chaining a change's entries last keeps that short and keeps the lock out of deadlocks with the change's own locks. The cost, measured 2026-12-23, is in docs/concepts/identity.md.

## Source

> Each audit entry carries the hash of the entry before it, and a command verifies the chain.

D-250, docs/DESIGN.md.