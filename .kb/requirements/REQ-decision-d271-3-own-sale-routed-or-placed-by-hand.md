---
title: On an account with a trading connection the orders of the owner's own sale are routed once confirmed; on an account without one they are shown for the owner to place by hand.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-271#3
origin:
  kind: import
  ref: design-decisions:D-271#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: On an account with a trading connection the orders of the owner's own sale are routed once confirmed; on an account without one they are shown for the owner to place by hand.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dbc21d4b986b8bc534f2e9b38731fb1797d814e6b7e06fc9e1e2691c98df3b24
semantic_inventory:
  - claim_key: CLAIM-AEB86AECC6A41E3F
    claim_text: On an account with a trading connection the orders of the owner's own sale are routed once confirmed
    role: descriptive
    status: missing
    span:
      start: 0
      end: 100
    subjects:
      - execution.own_sale_route
  - claim_key: CLAIM-33867B4072B1E693
    claim_text: on an account without one they are shown for the owner to place by hand
    role: descriptive
    status: missing
    span:
      start: 102
      end: 173
    subjects:
      - execution.own_sale_route
logic_claims:
  - CLAIM-AEB86AECC6A41E3F
  - CLAIM-33867B4072B1E693
id: REQ-decision-d271-3-own-sale-routed-or-placed-by-hand
type: req
---
On an account with a trading connection the orders of the owner's own sale are routed once confirmed; on an account without one they are shown for the owner to place by hand.

## Context

Reason not stated beyond the decision's own text.

## Source

> That sale is the owner's own action, not an agent's intent, so the fief's mode doesn't limit it. The owner confirms it with a passkey check. On an account with a trading connection its orders are then routed; on an account without one they are shown for the owner to place by hand and matched when the import arrives. A holding with no price doesn't hold back the rest: the others are sold, and that one is shown for the owner to price.

docs/DESIGN.md, D-271.