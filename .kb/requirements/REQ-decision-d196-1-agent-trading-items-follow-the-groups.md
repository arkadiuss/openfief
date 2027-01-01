---
title: The Inbox puts a comparison with the broker that is late under data coming in, a difference between the ledger and the broker under numbers to check, and what of agent trading waits for the owner's answer under decisions.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-196#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The Inbox puts a comparison with the broker that is late under data coming in, a difference between the ledger and the broker under numbers to check, and what of agent trading waits for the owner's answer under decisions.
origin:
  kind: import
  ref: design-decisions:D-196#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-951873642610BCEB
    claim_text: The Inbox puts a comparison with the broker that is late under data coming in, a difference between the ledger and the broker under numbers to check, and what of agent trading waits for the owner's answer under decisions
    role: descriptive
    status: missing
    span:
      start: 0
      end: 220
    subjects:
      - attention.agent_trading_items_follow_the_groups
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d0bf20c2a2fa2731cd66f714be3e81cf159175c79fbd14571528a063c29f7669
logic_claims:
  - CLAIM-951873642610BCEB
id: REQ-decision-d196-1-agent-trading-items-follow-the-groups
type: req
---
The Inbox puts a comparison with the broker that is late under data coming in, a difference between the ledger and the broker under numbers to check, and what of agent trading waits for the owner's answer under decisions.

## Context

One Inbox for the tracker and the agents. The exploratory `REQ-attention-agent-trading-groups` says it for each kind.

## Source

> The items of agent trading (section 4) follow the same three groups: a comparison with the broker that is late is data coming in, a difference between the ledger and the broker is a number to check, and what waits for the owner's answer, such as a direct trade, a suspended fief, an unaccounted order or a kept fill, is a decision.

docs/DESIGN.md, D-196.