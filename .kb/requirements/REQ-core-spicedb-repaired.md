---
title: A running core repairs what SpiceDB missed
status: open
firmness: exploratory
tags:
  - identity
  - core
  - decision:D-164
semantic_text: A running core must reconcile the authorization model with its tables shortly after a change of a grant or a placement that may not have reached it, again until that succeeds, and every few minutes otherwise.
rationale: Outside a demo only the start reconciled, so a grant that SpiceDB missed, or an ended one it still held, stayed so until a restart. A reconcile with nothing to do took about 5 ms with 20 accounts and as many grants.
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:19.271Z'
semantic_inventory:
  - claim_key: CLAIM-00EFE9C2ACD68EFB
    claim_text: A running core must reconcile the authorization model with its tables shortly after a change of a grant or a placement that may not have reached it, again until that succeeds, and every few minutes otherwise
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 207
    subjects:
      - identity.model_repair
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a52bdfbc03e690ee8ad373ed396a861ebd008ff2b7a077a8bf4086eb6697c596
logic_claims:
  - CLAIM-00EFE9C2ACD68EFB
id: REQ-core-spicedb-repaired
type: req
---
A running core must reconcile the authorization model with its tables shortly after a change of a grant or a placement that may not have reached it, again until that succeeds, and every few minutes otherwise.

## Context

Outside a demo only the start reconciled, so a grant that SpiceDB missed, or an ended one it still held, stayed so until a restart. A reconcile with nothing to do took about 5 ms with 20 accounts and as many grants.

## Source

The security review of the grants' fix and its author's own check of the writers, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.