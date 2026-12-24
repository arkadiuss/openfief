---
title: No order is placed for an intent past its expiry
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-249
semantic_text: An order isn't placed for a routed intent that is past its own expiry, and the intent's reservation is released.
rationale: After downtime an order would otherwise go out on a price and a thesis its agent gave up on.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24
  recorded_at: '2026-12-24T04:57:14.291Z'
semantic_inventory:
  - claim_key: CLAIM-C0777CBDF3F78467
    claim_text: An order isn't placed for a routed intent that is past its own expiry, and the intent's reservation is released
    role: descriptive
    status: missing
    span:
      start: 0
      end: 111
    subjects:
      - execution.expired_not_placed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d5f491060863dab6761986f3848aef11efd72ba894fc4cb3113618a39dc4d6da
logic_claims:
  - CLAIM-C0777CBDF3F78467
id: REQ-execution-expired-not-placed
type: req
---
An order isn't placed for a routed intent that is past its own expiry, and the intent's reservation is released.

## Context

After downtime an order would otherwise go out on a price and a thesis its agent gave up on.

## Source

> **[D-249]** An intent's lifecycle, and that of the order it becomes:

Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24.