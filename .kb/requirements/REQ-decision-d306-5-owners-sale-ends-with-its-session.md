---
title: The owner's own sale expires as an intent does, but for one whose market's close isn't known, which stays open until they cancel it, and when it ends with units unsold an attention item says so.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-306#5
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The owner's own sale expires as an intent does, but for one whose market's close isn't known, which stays open until they cancel it, and when it ends with units unsold an attention item says so.
origin:
  kind: import
  ref: design-decisions:D-306#5
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-96AA14255089917E
    claim_text: The owner's own sale expires as an intent does, but for one whose market's close isn't known, which stays open until they cancel it, and when it ends with units unsold an attention item says so
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 193
    subjects:
      - execution.owners_sale_ends_with_its_session
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ad9e2ee2ed9e86af94c79497c4d8416b09cf04c6a96fa2743bfb9e1cc3067f8f
logic_claims:
  - CLAIM-96AA14255089917E
id: REQ-decision-d306-5-owners-sale-ends-with-its-session
type: req
---
The owner's own sale expires as an intent does, but for one whose market's close isn't known, which stays open until they cancel it, and when it ends with units unsold an attention item says so.

## Context

It only sheds risk, so an unknown close doesn't hold it back.

## Source

> An intent may carry an expiry of its own, which its agent sets. One that carries none expires at the close of the trading session it was meant for, as a request to approve it does (D-276): for an intent sent after the close, that is the next session. Expiry ends an intent as D-249 has it: before routing its reservation is released, and a routed or working order is cancelled. In manual mode an intent the owner hasn't marked placed ends only when the session after that one opens, so there is time to mark an order placed late in the day. One the owner has marked placed doesn't expire, since its order is at the institution: it waits for its import (D-291). The owner's own sale ends the same way, and when it ends with units unsold an attention item (D-130) says so. Where the market's close isn't known, the owner's sale carries no end and stays open until they cancel it.

docs/DESIGN.md, D-306.