---
title: While the agents' toggle is off, no agent is woken, no fief is activated and every new intent is refused.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-212#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: While the agents' toggle is off, no agent is woken, no fief is activated and every new intent is refused.
origin:
  kind: import
  ref: design-decisions:D-212#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-8FD52B4496688052
    claim_text: While the agents' toggle is off, no agent is woken, no fief is activated and every new intent is refused
    role: descriptive
    status: missing
    span:
      start: 0
      end: 104
    subjects:
      - models.agents_off_wakes_activates_accepts_nothing
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 80a9cff130e2bac2dbf4d8be58c444bb1453450f41d75df02793c4d7078883cf
logic_claims:
  - CLAIM-8FD52B4496688052
id: REQ-decision-d212-2-agents-off-wakes-activates-accepts-nothing
type: req
---
While the agents' toggle is off, no agent is woken, no fief is activated and every new intent is refused.

## Context

It is the switch the owner reaches without a passkey. Kills, the owner's own sale and what already runs at the broker don't depend on it.

## Source

> Agents have a toggle there too, off by default: while it is off, no agent is woken, no fief is activated and every new intent is refused.

docs/DESIGN.md, D-212.