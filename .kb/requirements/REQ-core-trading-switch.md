---
title: The core makes the agents' trading only when it is started with trading switched on for the simulated broker
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-212
  - decision:D-263
semantic_text: The core makes the agents' budget ledger, order gateway and trading connection only when it is started with trading set to simulated; trading is off by default, any other value is refused, and while it is off the core opens no connections to the database for it.
rationale: 'An install that doesn''t trade has no code running that could send an order. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68, D-212, D-248, D-250, D-263 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T01:07:28.000Z'
semantic_inventory:
  - claim_key: CLAIM-D4D0216FCB9ED149
    claim_text: The core makes the agents' budget ledger, order gateway and trading connection only when it is started with trading set to simulated
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 132
    subjects:
      - core.trading_switch
  - claim_key: CLAIM-EBAA15E5CFBA806D
    claim_text: trading is off by default, any other value is refused, and while it is off the core opens no connections to the database for it
    role: descriptive
    status: missing
    span:
      start: 134
      end: 261
    subjects:
      - core.trading_switch
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8b6158d7b066b37fa2fe63375e21957393050ac616f4096c25fcf53c1ed41c8d
logic_claims:
  - CLAIM-D4D0216FCB9ED149
  - CLAIM-EBAA15E5CFBA806D
id: REQ-core-trading-switch
type: req
---
The core makes the agents' budget ledger, order gateway and trading connection only when it is started with trading set to simulated; trading is off by default, any other value is refused, and while it is off the core opens no connections to the database for it.

## Context

An install that doesn't trade has no code running that could send an order. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68, D-212, D-248, D-250, D-263 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26.