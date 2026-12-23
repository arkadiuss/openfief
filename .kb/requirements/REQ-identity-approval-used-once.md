---
title: A change is made with an approval once, and only as signed
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must make a change with an approval only when the content it is about to apply is the content that was signed, and must use the approval once, in the transaction of the change, so that of two consumers with one approval only one makes its change.
rationale: D-244 binds the approval to the exact change. A signature that could be used twice, or for what the consumer changed since, would approve something the owner never saw. P-84, a proposal, says the signature is used once and never accepted again; the conditional write in the consumer's own transaction is the agent's design.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:51.684Z'
semantic_inventory:
  - claim_key: CLAIM-EFF25304754F060D
    claim_text: The core must make a change with an approval only when the content it is about to apply is the content that was signed, and must use the approval once, in the transaction of the change, so that of two consumers with one approval only one makes its change
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 254
    subjects:
      - approval.use
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2035ea9bc354a21a9e145a702e1a694e82ef8ab14bc37d2e2a68c950238db927
logic_claims:
  - CLAIM-EFF25304754F060D
id: REQ-identity-approval-used-once
type: req
---
The core must make a change with an approval only when the content it is about to apply is the content that was signed, and must use the approval once, in the transaction of the change, so that of two consumers with one approval only one makes its change.

## Context

D-244 binds the approval to the exact change. A signature that could be used twice, or for what the consumer changed since, would approve something the owner never saw. P-84, a proposal, says the signature is used once and never accepted again; the conditional write in the consumer's own transaction is the agent's design.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.