---
title: Agents have a toggle of their own under the agents-and-models switch in Settings, off by default.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-212#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: Agents have a toggle of their own under the agents-and-models switch in Settings, off by default.
origin:
  kind: import
  ref: design-decisions:D-212#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T22:31:52.000Z'
semantic_inventory:
  - claim_key: CLAIM-3AC3295B958A746E
    claim_text: Agents have a toggle of their own under the agents-and-models switch in Settings, off by default
    role: descriptive
    status: missing
    span:
      start: 0
      end: 96
    subjects:
      - models.agents_toggle_off_by_default
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e4ce51c1deee15f3bcf437a210bae09bf585a861cfc744354363caa5f04259b9
logic_claims:
  - CLAIM-3AC3295B958A746E
id: REQ-decision-d212-1-agents-toggle-off-by-default
type: req
---
Agents have a toggle of their own under the agents-and-models switch in Settings, off by default.

## Context

`REQ-models-switch-default-off` names the toggles of the Ask box, the maintainer and the MCP server, not this one.

## Source

> Agents have a toggle there too, off by default: while it is off, no agent is woken, no fief is activated and every new intent is refused.

docs/DESIGN.md, D-212.