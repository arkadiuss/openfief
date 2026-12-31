---
title: A fief's agent wakes by default once a week for a long-term thesis and once per trading day after the close for a short-term one.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-260#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A fief's agent wakes by default once a week for a long-term thesis and once per trading day after the close for a short-term one.
origin:
  kind: import
  ref: design-decisions:D-260#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-062AF5023918B235
    claim_text: A fief's agent wakes by default once a week for a long-term thesis and once per trading day after the close for a short-term one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 128
    subjects:
      - orchestration.how_often_an_agent_runs_unless_the_owner_says
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ab01864263a47200f6d3189bc6e6b65db706cbe64e6690f2f09dab7d767534f8
logic_claims:
  - CLAIM-062AF5023918B235
id: REQ-decision-d260-1-default-wake-schedule
type: req
---
A fief's agent wakes by default once a week for a long-term thesis and once per trading day after the close for a short-term one.

## Context

The thesis's horizon says how often a look is worth its cost. After several missed closes there is one wake.

## Source

> Each fief has a schedule the owner can change, by default once a week for a long-term thesis and once per trading day after the close for a short-term one.

docs/DESIGN.md, D-260.