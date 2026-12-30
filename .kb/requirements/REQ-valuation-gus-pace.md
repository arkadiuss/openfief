---
title: A GUS client must start at most five requests a second.
status: open
firmness: exploratory
tags:
  - connectors
semantic_text: A GUS client must start at most five requests a second.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. GUS answers anonymous clients five requests a second, and a connector that catches up asks for years of CPI in a row.'
origin:
  kind: agent
  ref: 'The author''s answer of 2026-12-29 about the first real deployment: data that wasn''t ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:31:59.000Z'
semantic_inventory:
  - claim_key: CLAIM-C9AFD1F64953F78F
    claim_text: A GUS client must start at most five requests a second
    role: normative
    status: missing
    span:
      start: 0
      end: 54
    subjects:
      - valuation.gus_pace
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b301a00651ffcd81568c3567a782f90584bbb19012fd2da8b055a247c5b4a132
logic_claims:
  - CLAIM-C9AFD1F64953F78F
id: REQ-valuation-gus-pace
type: req
---
A GUS client must start at most five requests a second.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. GUS answers anonymous clients five requests a second, and a connector that catches up asks for years of CPI in a row.

## Source

The author's answer of 2026-12-29 about the first real deployment: data that wasn't ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md.