---
title: 'A reinstalled agent is another agent: the orders the earlier install sent that haven''t reached a broker are refused and their reservations released, and the owner''s own sale isn''t touched.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-307#5
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: 'A reinstalled agent is another agent: the orders the earlier install sent that haven''t reached a broker are refused and their reservations released, and the owner''s own sale isn''t touched.'
origin:
  kind: import
  ref: design-decisions:D-307#5
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-8849DD408969562E
    claim_text: 'A reinstalled agent is another agent: the orders the earlier install sent that haven''t reached a broker are refused and their reservations released, and the owner''s own sale isn''t touched'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 187
    subjects:
      - fiefs.reinstalled_agent_is_another_agent
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dfb06a4ff63fa6fb8d757f4baf21f933e99af9b9c46b6f3c5203c800bb60332f
logic_claims:
  - CLAIM-8849DD408969562E
id: REQ-decision-d307-5-reinstalled-agent-is-another-agent
type: req
---
A reinstalled agent is another agent: the orders the earlier install sent that haven't reached a broker are refused and their reservations released, and the owner's own sale isn't touched.

## Context

The fief stays leased to the earlier install until the owner approves it again. An order already at the broker, or placed by hand, stays.

## Source

> A reinstalled agent is another agent: the orders the earlier install sent that haven't reached a broker are refused and their reservations released, and the owner's own sale isn't touched.

docs/DESIGN.md, D-307.