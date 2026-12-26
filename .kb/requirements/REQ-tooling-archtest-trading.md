---
title: Only one function of the core makes the agents' budget ledger and order gateway
status: open
firmness: exploratory
tags:
  - tooling
  - decision:D-248
  - decision:D-250
semantic_text: Only newTrading in cmd/core makes a budget ledger or an order gateway outside the package that declares them; the architecture tests fail for any other code that calls their constructors or writes a literal of either.
rationale: 'Another one could be without the audit log, the fiefs'' own rules or the comparison with the broker, and nothing at run time would show it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-248 and D-250 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T01:46:37.000Z'
semantic_inventory:
  - claim_key: CLAIM-0A61B19BE4BC51A7
    claim_text: Only newTrading in cmd/core makes a budget ledger or an order gateway outside the package that declares them
    role: descriptive
    status: missing
    span:
      start: 0
      end: 108
    subjects:
      - tooling.archtest_trading
  - claim_key: CLAIM-B248E91805C87933
    claim_text: the architecture tests fail for any other code that calls their constructors or writes a literal of either
    role: descriptive
    status: missing
    span:
      start: 110
      end: 216
    subjects:
      - tooling.archtest_trading
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3e9e341c66456ab100c0b2b3c9e4a60982368156c34078a651dbad32df4ba9aa
logic_claims:
  - CLAIM-0A61B19BE4BC51A7
  - CLAIM-B248E91805C87933
id: REQ-tooling-archtest-trading
type: req
---
Only newTrading in cmd/core makes a budget ledger or an order gateway outside the package that declares them; the architecture tests fail for any other code that calls their constructors or writes a literal of either.

## Context

Another one could be without the audit log, the fiefs' own rules or the comparison with the broker, and nothing at run time would show it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-248 and D-250 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26.