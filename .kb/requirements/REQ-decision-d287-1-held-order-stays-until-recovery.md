---
title: An order already routed and not yet sent is held as it is while the gateway can't send, and is sent when the gateway recovers, unless its intent has expired or a kill stands.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-287#1
origin:
  kind: import
  ref: design-decisions:D-287#1
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: An order already routed and not yet sent is held as it is while the gateway can't send, and is sent when the gateway recovers, unless its intent has expired or a kill stands.
semantic_inventory:
  - claim_key: CLAIM-CD11EC38183995FF
    claim_text: An order already routed and not yet sent is held as it is while the gateway can't send, and is sent when the gateway recovers, unless its intent has expired or a kill stands
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 173
    subjects:
      - execution.unsent_order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 93dd2cc89b86d0e7301191e55ca8423610d29933b1f90efe444b9948db758c3f
logic_claims:
  - CLAIM-CD11EC38183995FF
id: REQ-decision-d287-1-held-order-stays-until-recovery
type: req
---
An order already routed and not yet sent is held as it is while the gateway can't send, and is sent when the gateway recovers, unless its intent has expired or a kill stands.

## Context

Reason not stated beyond the decision's own text.

## Source

> An order already routed and not yet sent is held as it is. When the gateway recovers the order is sent, unless its intent has expired or a kill stands, which end it as they would any routed order (D-249).

docs/DESIGN.md, D-287.