---
title: Each stored policy decision, the one made when an intent is sent and the one made when the owner approves it, keeps the quote its price band judged
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - P-71
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T19:30:41.250Z'
semantic_text: Each stored policy decision, the one made when an intent is sent and the one made when the owner approves it, keeps the quote its price band judged; that is the price, what the price is, its age in trading days and the tick, whole or not at all.
rationale: A decision made from the last close has to say so afterwards (P-71, proposed), also when the lease and not a rule denied the intent.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f796186d33eb757d48d47e4b2d2454a083e4ec54ef782ce15e23f4f407eeea6e
semantic_inventory:
  - claim_key: CLAIM-ABADD5B0481F30C0
    claim_text: Each stored policy decision, the one made when an intent is sent and the one made when the owner approves it, keeps the quote its price band judged
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 147
    subjects:
      - execution.stored_decision_quote
  - claim_key: CLAIM-9AE5463C9B4D7412
    claim_text: that is the price, what the price is, its age in trading days and the tick, whole or not at all
    role: descriptive
    status: missing
    span:
      start: 149
      end: 244
    subjects:
      - execution.stored_decision_quote
logic_claims:
  - CLAIM-ABADD5B0481F30C0
  - CLAIM-9AE5463C9B4D7412
id: REQ-execution-decision-quote-stored
type: req
---
Each stored policy decision, the one made when an intent is sent and the one made when the owner approves it, keeps the quote its price band judged; that is the price, what the price is, its age in trading days and the tick, whole or not at all.

## Context

A decision made from the last close has to say so afterwards (P-71, proposed), also when the lease and not a rule denied the intent. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.