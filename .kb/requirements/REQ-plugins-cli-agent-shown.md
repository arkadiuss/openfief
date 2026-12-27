---
title: The CLI says what an agent is told and may do
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-46
  - decision:D-90
  - decision:D-240
semantic_text: The install summary of a plugin with the agent capability says that it is told the thesis, holdings and lease of the fief leased to it and asks to trade for that fief within its rules, and an upgrade that adds the capability says that it trades for such a fief.
rationale: 'The word agent alone doesn''t tell the owner that it will see and trade a part of their money. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
semantic_inventory:
  - claim_key: CLAIM-E6E27C4CAC6CCF16
    claim_text: The install summary of a plugin with the agent capability says that it is told the thesis, holdings and lease of the fief leased to it and asks to trade for that fief within its rules, and an upgrade that adds the capability says that it trades for such a fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 260
    subjects:
      - plugins.cli_agent_text
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b34977117952955090ef121a942c35135a13165f906385aacd106458874af804
logic_claims:
  - CLAIM-E6E27C4CAC6CCF16
id: REQ-plugins-cli-agent-shown
type: req
---
The install summary of a plugin with the agent capability says that it is told the thesis, holdings and lease of the fief leased to it and asks to trade for that fief within its rules, and an upgrade that adds the capability says that it trades for such a fief.

## Context

The word agent alone doesn't tell the owner that it will see and trade a part of their money. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26.