---
title: Each audit entry carries the hash of the entry before it and its own, over every field it holds
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
semantic_text: Each audit entry must carry the hash of the entry before it and its own hash, made over a versioned encoding of every field its row holds, so that an entry changed, removed, inserted or moved breaks the chain; the encoding of a version never changes.
rationale: The database refuses an UPDATE or a DELETE of an entry (D-211), but its administrator can switch that off. The chain makes such a change show. It can't show a rewrite of the whole chain, or that its newest entries were cut off, without a head kept outside the database. SHA-256, the length-prefixed encoding and the version are the agent's choices.
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:30.756Z'
semantic_inventory:
  - claim_key: CLAIM-9C5AFA344606A0A6
    claim_text: Each audit entry must carry the hash of the entry before it and its own hash, made over a versioned encoding of every field its row holds, so that an entry changed, removed, inserted or moved breaks the chain
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 208
    subjects:
      - audit.chain_link
  - claim_key: CLAIM-1C1FB6F21B9AC230
    claim_text: the encoding of a version never changes
    role: descriptive
    status: missing
    span:
      start: 210
      end: 249
    subjects:
      - audit.chain_link
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f85b9dc5bce3b81172b83aecc8984d5c7956eaff485955f890aed2f43d80a8fa
logic_claims:
  - CLAIM-9C5AFA344606A0A6
  - CLAIM-1C1FB6F21B9AC230
id: REQ-identity-audit-chain-link
type: req
---
Each audit entry must carry the hash of the entry before it and its own hash, made over a versioned encoding of every field its row holds, so that an entry changed, removed, inserted or moved breaks the chain; the encoding of a version never changes.

## Context

The database refuses an UPDATE or a DELETE of an entry (D-211), but its administrator can switch that off. The chain makes such a change show. It can't show a rewrite of the whole chain, or that its newest entries were cut off, without a head kept outside the database. SHA-256, the length-prefixed encoding and the version are the agent's choices.

## Source

> Each audit entry carries the hash of the entry before it, and a command verifies the chain.

D-250, docs/DESIGN.md.