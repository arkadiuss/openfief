---
title: A move from compound to sweep keeps the lease where it is; shrinking it is a lease change.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-265#5
origin:
  kind: import
  ref: design-decisions:D-265#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A move from compound to sweep keeps the lease where it is; shrinking it is a lease change.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f1ab1e3c361a5d06be33c26024b63fc3e7c8c5619865dfc7bbf5f188eb27b24c
semantic_inventory:
  - claim_key: CLAIM-7E4B40D0C356E85F
    claim_text: A move from compound to sweep keeps the lease where it is
    role: descriptive
    status: missing
    span:
      start: 0
      end: 57
    subjects:
      - fiefs.sweep_keeps_lease
  - claim_key: CLAIM-62D9AF17ED531A67
    claim_text: shrinking it is a lease change
    role: descriptive
    status: missing
    span:
      start: 59
      end: 89
    subjects:
      - fiefs.sweep_keeps_lease
logic_claims:
  - CLAIM-7E4B40D0C356E85F
  - CLAIM-62D9AF17ED531A67
id: REQ-decision-d265-5-compound-to-sweep-keeps-the-lease
type: req
---
A move from compound to sweep keeps the lease where it is; shrinking it is a lease change.

## Context

Reason not stated beyond the decision's own text.

## Source

> After a fief is approved, the owner can change its gains setting, its ceiling and its drawdown limit (D-237, D-246). Loosening one, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval (D-244); tightening one doesn't. A drawdown limit narrowed past where the fief already is suspends it at once. A ceiling can't be set below the fief's current lease, which includes gains already compounded into it. A move from compound to sweep keeps the lease where it is; shrinking it is a lease change.

docs/DESIGN.md, D-265.