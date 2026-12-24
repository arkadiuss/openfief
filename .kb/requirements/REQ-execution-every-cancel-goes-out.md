---
title: Every cancel is sent, whatever is unavailable
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
semantic_text: 'A cancel of one intent''s order is sent to the broker while the audit log, the reconciliation or the ledger is unavailable: the order of an intent the ledger can''t read in time is found on the broker''s list by its reference, no other order is cancelled, and the caller is told what failed.'
rationale: Cancellations still go through when everything else is unavailable (D-248).
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:18:59.214Z'
semantic_inventory:
  - claim_key: CLAIM-1E38F7611DB566C9
    claim_text: 'A cancel of one intent''s order is sent to the broker while the audit log, the reconciliation or the ledger is unavailable: the order of an intent the ledger can''t read in time is found on the broker''s list by its reference, no other order is cancelled, and the caller is told what failed'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 287
    subjects:
      - execution.cancel_delivery
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c04e3d3850194406c54d5664fb2d12f659746b7548b4111324fc96603246f0e2
logic_claims:
  - CLAIM-1E38F7611DB566C9
id: REQ-execution-every-cancel-goes-out
type: req
---
A cancel of one intent's order is sent to the broker while the audit log, the reconciliation or the ledger is unavailable: the order of an intent the ledger can't read in time is found on the broker's list by its reference, no other order is cancelled, and the caller is told what failed.

## Context

Cancellations still go through when everything else is unavailable (D-248).

## Source

> Every cancellation is still sent, whatever is unavailable (D-248).

The author's decision on orders that wait, 2026-12-24, given in the coordinator session's brief.