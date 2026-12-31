---
title: Tightening a fief's scope or a rule applies to intents not yet routed and touches no routed order, and the page that tightens says how many of the fief's orders are open.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-302#5
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: Tightening a fief's scope or a rule applies to intents not yet routed and touches no routed order, and the page that tightens says how many of the fief's orders are open.
origin:
  kind: import
  ref: design-decisions:D-302#5
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-FFC5CC3D9D8BF014
    claim_text: Tightening a fief's scope or a rule applies to intents not yet routed and touches no routed order, and the page that tightens says how many of the fief's orders are open
    role: descriptive
    status: missing
    span:
      start: 0
      end: 169
    subjects:
      - execution.tightening_touches_no_routed_order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 150f9e02249430f7caf06ddabc6e613650b47ba99ad6c1a34e5c597186830d99
logic_claims:
  - CLAIM-FFC5CC3D9D8BF014
id: REQ-decision-d302-5-tightening-touches-no-routed-order
type: req
---
Tightening a fief's scope or a rule applies to intents not yet routed and touches no routed order, and the page that tightens says how many of the fief's orders are open.

## Context

A routed order was allowed when it was sent. Who wants it stopped kills or cancels.

## Source

> A fief's scope (D-240) limits what its agent may acquire. The instrument list and the maximum notional per order apply to a buy. While the fief is active and its scope hasn't expired, its agent can always sell what the fief holds: in one order, since each holding keeps the fee of one complete exit reserved (D-241), and also after the owner took the instrument off the list, until the fief holds none. Limit orders only, the price band, the rate limit and minimum liquidity apply to a sale as to a buy (D-242). The sides are the owner's choice, and the form says that a fief set to buy only leaves every sale to the owner. Once the expiry has passed, every intent is rejected, a sale too: the fief stays active, the orders it already has stay as they are, and the owner sets a later expiry as a looser setting (D-265). Tightening the scope or a rule, like lowering the mode (D-268), applies to intents not yet routed and touches no routed order: the page that tightens says how many of the fief's orders are open, and a kill stops them (D-245).

docs/DESIGN.md, D-302.