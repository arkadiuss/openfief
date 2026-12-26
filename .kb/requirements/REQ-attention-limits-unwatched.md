---
title: A fief whose drawdown limit can't be checked, or couldn't be on past days, has an attention item
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
semantic_text: A fief that trades while its drawdown limit can't be checked has an attention item, after 15 minutes when the check itself fails; past days in a row on which a fief had no value have one item, which names the first of them; each closes once the limit is checked again or the days have their values, and none changes before a core that started has checked the fief.
rationale: 'Nothing suspends such a fief for falling too far, so the owner has to know, and an outage of a week is one thing to tell. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26
  recorded_at: '2026-12-26T03:12:42.000Z'
semantic_inventory:
  - claim_key: CLAIM-5AC51E66B424419B
    claim_text: A fief that trades while its drawdown limit can't be checked has an attention item, after 15 minutes when the check itself fails
    role: normative
    status: missing
    span:
      start: 0
      end: 128
    subjects:
      - attention.limits_unwatched
  - claim_key: CLAIM-9D096061E5901BEF
    claim_text: past days in a row on which a fief had no value have one item, which names the first of them
    role: descriptive
    status: missing
    span:
      start: 130
      end: 222
    subjects:
      - attention.limits_unwatched
  - claim_key: CLAIM-FA973635FB63F57C
    claim_text: each closes once the limit is checked again or the days have their values, and none changes before a core that started has checked the fief
    role: normative
    status: ontology_gap
    span:
      start: 224
      end: 363
    subjects:
      - attention.limits_unwatched
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6bdd4377e384dd5b46a299d4abcf69936ca06b73e005e2c721df2c8fde2bb3d2
logic_claims:
  - CLAIM-5AC51E66B424419B
  - CLAIM-9D096061E5901BEF
  - CLAIM-FA973635FB63F57C
id: REQ-attention-limits-unwatched
type: req
---
A fief that trades while its drawdown limit can't be checked has an attention item, after 15 minutes when the check itself fails; past days in a row on which a fief had no value have one item, which names the first of them; each closes once the limit is checked again or the days have their values, and none changes before a core that started has checked the fief.

## Context

Nothing suspends such a fief for falling too far, so the owner has to know, and an outage of a week is one thing to tell. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26.