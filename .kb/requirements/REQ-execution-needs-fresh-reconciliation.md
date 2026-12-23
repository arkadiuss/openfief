---
title: A new intent needs a recent good reconciliation
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
semantic_text: A new intent is refused while the latest reconciliation of its fief's account failed or is older than a limit, or found a difference of the fief's that nothing explains; a cancel never is.
rationale: The gateway rejects every new intent while the reconciliation state is unavailable or stale (D-248).
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:37.651Z'
semantic_inventory:
  - claim_key: CLAIM-5BF837F6A4F536F9
    claim_text: A new intent is refused while the latest reconciliation of its fief's account failed or is older than a limit, or found a difference of the fief's that nothing explains
    role: descriptive
    status: missing
    span:
      start: 0
      end: 168
    subjects:
      - execution.fresh_reconciliation
  - claim_key: CLAIM-ECF7EEC1265C2773
    claim_text: a cancel never is
    role: descriptive
    status: missing
    span:
      start: 170
      end: 187
    subjects:
      - execution.fresh_reconciliation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f9ed89b466b9a936a3eddb7650227e3ec3c061fe382f8d0ba0f815e3149d0705
logic_claims:
  - CLAIM-5BF837F6A4F536F9
  - CLAIM-ECF7EEC1265C2773
id: REQ-execution-needs-fresh-reconciliation
type: req
---
A new intent is refused while the latest reconciliation of its fief's account failed or is older than a limit, or found a difference of the fief's that nothing explains; a cancel never is.

## Context

The gateway rejects every new intent while the reconciliation state is unavailable or stale (D-248).

## Source

> **[D-248]** If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.