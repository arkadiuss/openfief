---
title: The form that sets a fief's rules says that a fief set to buy only leaves every sale to the owner.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-302#6
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The form that sets a fief's rules says that a fief set to buy only leaves every sale to the owner.
origin:
  kind: import
  ref: design-decisions:D-302#6
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-F21F1A34D3DEBE32
    claim_text: The form that sets a fief's rules says that a fief set to buy only leaves every sale to the owner
    role: descriptive
    status: missing
    span:
      start: 0
      end: 97
    subjects:
      - execution.buy_only_fief_leaves_sales_to_the_owner
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 56bcfa78cc76f5d72d013f3d9f39d08a72053157dbc9885f73ead10a12f3e008
logic_claims:
  - CLAIM-F21F1A34D3DEBE32
id: REQ-decision-d302-6-buy-only-fief-leaves-sales-to-the-owner
type: req
---
The form that sets a fief's rules says that a fief set to buy only leaves every sale to the owner.

## Context

The agent can't get such a fief out of a holding, so the owner has to know that before they approve it.

## Source

> A fief's scope (D-240) limits what its agent may acquire. The instrument list and the maximum notional per order apply to a buy. While the fief is active and its scope hasn't expired, its agent can always sell what the fief holds: in one order, since each holding keeps the fee of one complete exit reserved (D-241), and also after the owner took the instrument off the list, until the fief holds none. Limit orders only, the price band, the rate limit and minimum liquidity apply to a sale as to a buy (D-242). The sides are the owner's choice, and the form says that a fief set to buy only leaves every sale to the owner. Once the expiry has passed, every intent is rejected, a sale too: the fief stays active, the orders it already has stay as they are, and the owner sets a later expiry as a looser setting (D-265). Tightening the scope or a rule, like lowering the mode (D-268), applies to intents not yet routed and touches no routed order: the page that tightens says how many of the fief's orders are open, and a kill stops them (D-245).

docs/DESIGN.md, D-302.