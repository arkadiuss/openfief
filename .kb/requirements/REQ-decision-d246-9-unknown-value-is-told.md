---
title: A fief's drawdown limit isn't checked while a holding's latest price is disputed, or is more than five trading days old and the fief has bought more of it since, and an attention item says so.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-246#9
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A fief's drawdown limit isn't checked while a holding's latest price is disputed, or is more than five trading days old and the fief has bought more of it since, and an attention item says so.
origin:
  kind: import
  ref: design-decisions:D-246#9
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-B2784464BAF4C433
    claim_text: A fief's drawdown limit isn't checked while a holding's latest price is disputed, or is more than five trading days old and the fief has bought more of it since, and an attention item says so
    role: descriptive
    status: missing
    span:
      start: 0
      end: 191
    subjects:
      - fiefs.unknown_value_is_told
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d69506e0b6ffb4a16328bcd3596953b991bc26e6bce1e1a1575dfcd66e80cd8d
logic_claims:
  - CLAIM-B2784464BAF4C433
id: REQ-decision-d246-9-unknown-value-is-told
type: req
---
A fief's drawdown limit isn't checked while a holding's latest price is disputed, or is more than five trading days old and the fief has bought more of it since, and an attention item says so.

## Context

In both a value would be a guess, and it could suspend a fief that lost nothing. An attention item also tells of the other reasons why a value can't be worked out, such as a holding without any price.

## Source

> Two cases leave the value unknown, and with it the limit unchecked, and an attention item (D-130) says so: a holding whose latest price is disputed, and one the fief has bought more of since its latest price, when that price is more than five trading days old.

docs/DESIGN.md, D-246.