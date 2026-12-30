---
title: A fief on an account without a trading connection is approved only once the owner's fee rule can tell its fees, and estimates them by it
status: open
firmness: default
tags:
  - control-plane
  - decision:D-291
  - decision:D-78
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:16:07.909Z'
rationale: D-291 has the owner's rule stand for the broker's fee table. A minimum in another currency isn't converted, since the rate the broker would take isn't known.
semantic_text: A fief on an account without a trading connection isn't approved while the owner has set no fee rule on the account, or one whose minimum is in another currency than the fief's lease; while the rule can't be read the approval waits and the request isn't ended; the fee of an order of such a fief, a buy's and a sale's, is estimated as the rule's rate of what the order is worth, at least the rule's minimum, plus the rule's conversion rate when the price isn't in the reporting currency, rounded half up to the minor unit; a fief on an account with a trading connection takes its fees from the connection's schedule and needs no rule.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1c1be1a26fff18b60a60df3d6ab5142add51cabd6ad42eb15f8d58de182d1ba9
semantic_inventory:
  - claim_key: CLAIM-F909C50FE143863F
    claim_text: A fief on an account without a trading connection isn't approved while the owner has set no fee rule on the account, or one whose minimum is in another currency than the fief's lease
    role: descriptive
    status: missing
    span:
      start: 0
      end: 182
    subjects:
      - fiefs.owners_fee_rule
  - claim_key: CLAIM-4342EB05C25A2D40
    claim_text: while the rule can't be read the approval waits and the request isn't ended
    role: normative
    status: missing
    span:
      start: 184
      end: 259
    subjects:
      - fiefs.owners_fee_rule
  - claim_key: CLAIM-3D148D22683AF0B4
    claim_text: the fee of an order of such a fief, a buy's and a sale's, is estimated as the rule's rate of what the order is worth, at least the rule's minimum, plus the rule's conversion rate when the price isn't in the reporting currency, rounded half up to the minor unit
    role: normative
    status: ontology_gap
    span:
      start: 261
      end: 521
    subjects:
      - fiefs.owners_fee_rule
  - claim_key: CLAIM-CB01CDCB55368270
    claim_text: a fief on an account with a trading connection takes its fees from the connection's schedule and needs no rule
    role: descriptive
    status: missing
    span:
      start: 523
      end: 633
    subjects:
      - fiefs.owners_fee_rule
logic_claims:
  - CLAIM-F909C50FE143863F
  - CLAIM-4342EB05C25A2D40
  - CLAIM-3D148D22683AF0B4
  - CLAIM-CB01CDCB55368270
id: REQ-fiefs-owners-fee-rule
type: req
---
A fief on an account without a trading connection isn't approved while the owner has set no fee rule on the account, or one whose minimum is in another currency than the fief's lease; while the rule can't be read the approval waits and the request isn't ended; the fee of an order of such a fief, a buy's and a sale's, is estimated as the rule's rate of what the order is worth, at least the rule's minimum, plus the rule's conversion rate when the price isn't in the reporting currency, rounded half up to the minor unit; a fief on an account with a trading connection takes its fees from the connection's schedule and needs no rule.

## Context

The rates, minimums and accounts of the tests are synthetic.

## Source

D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them.