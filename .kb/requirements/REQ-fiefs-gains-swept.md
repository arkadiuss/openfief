---
title: Sale proceeds fill the shortfall first and whatever passes the lease is swept to the sleeve
status: open
firmness: exploratory
semantic_text: A fief's fees and realized losses not yet won back are one shortfall below its lease; a sale's net proceeds fill the shortfall first and whatever passes the lease is swept to the offensive sleeve, so a gain adds no buying power, and a top-up fills the shortfall without raising the lease.
tags:
  - control-plane
  - proposal:P-12
origin:
  kind: agent
  ref: Proposal P-12 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:32.394Z'
semantic_inventory:
  - claim_key: CLAIM-28D119BD4D89EAE0
    claim_text: A fief's fees and realized losses not yet won back are one shortfall below its lease
    role: descriptive
    status: missing
    span:
      start: 0
      end: 84
    subjects:
      - fiefs.sale_proceeds
  - claim_key: CLAIM-397878D3C9A250EB
    claim_text: a sale's net proceeds fill the shortfall first and whatever passes the lease is swept to the offensive sleeve, so a gain adds no buying power, and a top-up fills the shortfall without raising the lease
    role: descriptive
    status: missing
    span:
      start: 86
      end: 287
    subjects:
      - fiefs.sale_proceeds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2f123249909247c9b4b11694257e7e0847fc3516ba7adba16a168f0a81223b40
logic_claims:
  - CLAIM-28D119BD4D89EAE0
  - CLAIM-397878D3C9A250EB
id: REQ-fiefs-gains-swept
type: req
---
A fief's fees and realized losses not yet won back are one shortfall below its lease; a sale's net proceeds fill the shortfall first and whatever passes the lease is swept to the offensive sleeve, so a gain adds no buying power, and a top-up fills the shortfall without raising the lease.

## Context

The behaviour follows proposal P-12 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> Losses and fees are one shortfall below the lease, with no order between them. A sale's proceeds fill the shortfall first, and whatever passes the lease is swept.
>
> Top-up fills the shortfall and doesn't raise the lease. A lease change is a separate P-24 edge (active → active).

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.