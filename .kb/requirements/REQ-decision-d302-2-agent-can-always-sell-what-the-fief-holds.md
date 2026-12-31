---
title: While a fief is active and its scope hasn't expired, its agent can always sell what the fief holds, in one order and also after the owner took the instrument off the list.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-302#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: While a fief is active and its scope hasn't expired, its agent can always sell what the fief holds, in one order and also after the owner took the instrument off the list.
origin:
  kind: import
  ref: design-decisions:D-302#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-8D2A6A1FD29D5EBE
    claim_text: While a fief is active and its scope hasn't expired, its agent can always sell what the fief holds, in one order and also after the owner took the instrument off the list
    role: descriptive
    status: missing
    span:
      start: 0
      end: 170
    subjects:
      - execution.agent_can_always_sell_what_the_fief_holds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ed3c07cec0b98f6f41a8e4cf1c1d3b14e4c6a0196d1227cdea93db543f509fcd
logic_claims:
  - CLAIM-8D2A6A1FD29D5EBE
id: REQ-decision-d302-2-agent-can-always-sell-what-the-fief-holds
type: req
---
While a fief is active and its scope hasn't expired, its agent can always sell what the fief holds, in one order and also after the owner took the instrument off the list.

## Context

The reserved exit fee makes one order for the whole holding possible even with no money left. A fief that may only buy leaves every sale to the owner, and the band, the rate limit and minimum liquidity apply to a sale too, as the decision's next sentences say.

## Source

> While the fief is active and its scope hasn't expired, its agent can always sell what the fief holds: in one order, since each holding keeps the fee of one complete exit reserved (D-241), and also after the owner took the instrument off the list, until the fief holds none.

docs/DESIGN.md, D-302.