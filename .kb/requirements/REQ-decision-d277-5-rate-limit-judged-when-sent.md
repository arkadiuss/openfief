---
title: The rate limit is judged when an intent is sent and not again.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-277#5
origin:
  kind: import
  ref: design-decisions:D-277#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: The rate limit is judged when an intent is sent and not again.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7d9b7973b730df60d855299507d53a711fd40f81c3c46f8a05cbda7dda323b33
semantic_inventory:
  - claim_key: CLAIM-2825A2318A03AA8D
    claim_text: The rate limit is judged when an intent is sent and not again
    role: normative
    status: missing
    span:
      start: 0
      end: 61
    subjects:
      - execution.rate_limit_moment
logic_claims:
  - CLAIM-2825A2318A03AA8D
id: REQ-decision-d277-5-rate-limit-judged-when-sent
type: req
---
The rate limit is judged when an intent is sent and not again.

## Context

Reason not stated beyond the decision's own text.

## Source

> An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval. If a rule now denies, its reservation is released and the agent and the owner are told which rule. If a rule can't be checked then, because its data is missing, the approval isn't taken: the request keeps waiting and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker. The rate limit is judged when an intent is sent and not again.

docs/DESIGN.md, D-277.