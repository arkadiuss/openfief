---
title: For its drawdown limit, a fief's value takes each holding at the latest price there is for it, also where one holding's price is older than another's.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-246#8
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: For its drawdown limit, a fief's value takes each holding at the latest price there is for it, also where one holding's price is older than another's.
origin:
  kind: import
  ref: design-decisions:D-246#8
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-DDA1B21C79913600
    claim_text: For its drawdown limit, a fief's value takes each holding at the latest price there is for it, also where one holding's price is older than another's
    role: descriptive
    status: missing
    span:
      start: 0
      end: 149
    subjects:
      - fiefs.value_takes_the_latest_price_of_each_holding
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bd84878fb0538502ebbe67c9ed818aa28825ea6e978c891b0fdffa68748f5fc7
logic_claims:
  - CLAIM-DDA1B21C79913600
id: REQ-decision-d246-8-value-takes-the-latest-price-of-each-holding
type: req
---
For its drawdown limit, a fief's value takes each holding at the latest price there is for it, also where one holding's price is older than another's.

## Context

One late price would otherwise hide the fall of all the others. Only the check of the limit does so: the highest value isn't raised by an old price.

## Source

> A fief's value takes each holding at the latest price there is for it, also where one holding's price is older than another's, so a late price doesn't leave the limit unwatched.

docs/DESIGN.md, D-246.