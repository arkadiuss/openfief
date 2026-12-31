---
title: On an account without a trading connection a fief's fees are estimated by the account's fee rule, which the owner must have set, if only to zero, before the fief can be approved.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-291#8
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: On an account without a trading connection a fief's fees are estimated by the account's fee rule, which the owner must have set, if only to zero, before the fief can be approved.
origin:
  kind: import
  ref: design-decisions:D-291#8
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-0529921C31F30A19
    claim_text: On an account without a trading connection a fief's fees are estimated by the account's fee rule, which the owner must have set, if only to zero, before the fief can be approved
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 177
    subjects:
      - fiefs.fee_rule_must_be_set
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6f70f055fe17b34c74cd4681c264618e5e5b2e96649be0a61eb4d7438a394865
logic_claims:
  - CLAIM-0529921C31F30A19
id: REQ-decision-d291-8-fee-rule-must-be-set
type: req
---
On an account without a trading connection a fief's fees are estimated by the account's fee rule, which the owner must have set, if only to zero, before the fief can be approved.

## Context

A rule that was never set isn't one that charges nothing. Its minimum has to be in the lease's currency.

## Source

> On an account without a trading connection, a fief's fees are estimated by the account's fee rule (D-78), which the owner must have set, if only to zero, before the fief can be approved.

docs/DESIGN.md, D-291.