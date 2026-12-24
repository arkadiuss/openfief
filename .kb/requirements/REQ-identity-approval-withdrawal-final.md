---
title: A withdrawal that finds nothing to end leaves nothing in force
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: When the context that asked withdraws an approval, the core must end it if it is open, or approved and not used, waiting for an approval that is being finished at that moment.
rationale: A withdrawal that reads first and writes later can report that the request was decided while an approval that just committed stays usable.
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T19:48:04.150Z'
semantic_inventory:
  - claim_key: CLAIM-682D511111B9BA06
    claim_text: When the context that asked withdraws an approval, the core must end it if it is open, or approved and not used, waiting for an approval that is being finished at that moment
    role: condition
    status: missing
    span:
      start: 0
      end: 174
    subjects:
      - approval.withdrawal
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a774b269a2a9c2958dc0889c6152a78da91e42e675a9aaee4734693344cf9f5d
logic_claims:
  - CLAIM-682D511111B9BA06
id: REQ-identity-approval-withdrawal-final
type: req
---
When the context that asked withdraws an approval, the core must end it if it is open, or approved and not used, waiting for an approval that is being finished at that moment.

## Context

A withdrawal that reads first and writes later can report that the request was decided while an approval that just committed stays usable.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.