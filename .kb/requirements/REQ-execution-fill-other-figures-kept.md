---
title: A booked fill reported again with other figures is kept apart and suspends its fief.
status: open
firmness: exploratory
tags:
  - execution
semantic_text: 'A fill reported under a booked execution ID with other units, cost or fee changes no books: it is kept apart once, its fief is suspended, and it holds the fief back until the owner answers for it.'
rationale: It may be the broker's correction (D-290), which nothing books yet. D-247 has a fill that can't be booked kept, its fief suspended and the owner asked (D-294), and a booked ID takes only one answer. Silently taking it for a repeat hid it.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-294, and the review of alpha.4 on a fill reported again with other figures
  recorded_at: '2027-01-01T17:20:35.000Z'
semantic_inventory:
  - claim_key: CLAIM-A292EFF0E2428D00
    claim_text: 'A fill reported under a booked execution ID with other units, cost or fee changes no books: it is kept apart once, its fief is suspended, and it holds the fief back until the owner answers for it'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 195
    subjects:
      - FACT-SUBJECT-EXECUTION-FILL-OTHER-FIGURES
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 405b7c0f5defb2402c1a83bd298cc68094f626bf71e6caf10dc260ed85789647
logic_claims:
  - CLAIM-A292EFF0E2428D00
id: REQ-execution-fill-other-figures-kept
type: req
---
A fill reported under a booked execution ID with other units, cost or fee changes no books: it is kept apart once, its fief is suspended, and it holds the fief back until the owner answers for it.

## Context

It may be the broker's correction (D-290), which nothing books yet. D-247 has a fill that can't be booked kept, its fief suspended and the owner asked (D-294), and a booked ID takes only one answer. Silently taking it for a repeat hid it.

## Source

docs/DESIGN.md, D-247 and D-294, and the review of alpha.4 on a fill reported again with other figures.