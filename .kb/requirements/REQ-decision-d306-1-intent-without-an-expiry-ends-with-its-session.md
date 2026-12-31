---
title: An intent may carry an expiry of its own, and one that carries none expires at the close of the trading session it was meant for, which for an intent sent after the close is the next session.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-306#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: An intent may carry an expiry of its own, and one that carries none expires at the close of the trading session it was meant for, which for an intent sent after the close is the next session.
origin:
  kind: import
  ref: design-decisions:D-306#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-52D3B41F31FD3C75
    claim_text: An intent may carry an expiry of its own, and one that carries none expires at the close of the trading session it was meant for, which for an intent sent after the close is the next session
    role: descriptive
    status: missing
    span:
      start: 0
      end: 190
    subjects:
      - execution.intent_without_an_expiry_ends_with_its_session
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 81f3b956fc5e2c392b93bf2ab21b68acfd1cd54b056e56068f55890edbd7d7c5
logic_claims:
  - CLAIM-52D3B41F31FD3C75
id: REQ-decision-d306-1-intent-without-an-expiry-ends-with-its-session
type: req
---
An intent may carry an expiry of its own, and one that carries none expires at the close of the trading session it was meant for, which for an intent sent after the close is the next session.

## Context

No order stays open longer than anybody meant it to.

## Source

> An intent may carry an expiry of its own, which its agent sets. One that carries none expires at the close of the trading session it was meant for, as a request to approve it does (D-276): for an intent sent after the close, that is the next session.

docs/DESIGN.md, D-306.