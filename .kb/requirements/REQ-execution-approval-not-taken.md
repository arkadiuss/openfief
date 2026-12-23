---
title: An approval isn't taken while a rule can't be checked for want of data
status: open
semantic_text: 'When the owner approves an intent and no rule denies it but one can''t be checked because its data is missing, the approval has no effect: nothing is released, the intent keeps waiting as it was, and the result names each such rule and the data it lacked, a quote, a quote no more than five trading days old, with the age of the latest price, or a turnover, so the owner can approve again later; a rule whose data is missing when an intent is sent denies it.'
tags:
  - control-plane
  - proposal:P-85
firmness: exploratory
origin:
  kind: agent
  ref: Proposal P-85 in docs/proposals/control-plane.md (commit 40fc4243), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T18:14:56.911Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 803290d3a79768a84484306ef46fa6e799fca61b2f32a0fbe9defa681fb5e378
semantic_inventory:
  - claim_key: CLAIM-2EADAB45C63B3C73
    claim_text: When the owner approves an intent
    role: condition
    status: missing
    span:
      start: 0
      end: 33
    subjects:
      - execution.approval_outcome
  - claim_key: CLAIM-8FD19190C334475D
    claim_text: 'no rule denies it but one can''t be checked because its data is missing, the approval has no effect: nothing is released, the intent keeps waiting as it was, and the result names each such rule and the data it lacked, a quote, a quote no more than five trading days old, with the age of the latest price, or a turnover, so the owner can approve again later'
    role: normative
    status: missing
    span:
      start: 38
      end: 393
    subjects:
      - execution.approval_outcome
  - claim_key: CLAIM-90898C3FCA572FED
    claim_text: a rule whose data is missing when an intent is sent denies it
    role: normative
    status: missing
    span:
      start: 395
      end: 456
    subjects:
      - execution.approval_outcome
logic_claims:
  - CLAIM-2EADAB45C63B3C73
  - CLAIM-8FD19190C334475D
  - CLAIM-90898C3FCA572FED
id: REQ-execution-approval-not-taken
type: req
---
When the owner approves an intent and no rule denies it but one can't be checked because its data is missing, the approval has no effect: nothing is released, the intent keeps waiting as it was, and the result names each such rule and the data it lacked, a quote, a quote no more than five trading days old, with the age of the latest price, or a turnover, so the owner can approve again later; a rule whose data is missing when an intent is sent denies it.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Rules are checked again when the owner approves. An intent that waited for the owner is checked against the pre-trade rules once more at the moment of approval, since the quote may have moved while it waited (D-242, D-243). If a rule now denies, the reservation is released and the agent and the owner are told which rule. If a rule can't be checked just then, because its data is missing, the approval isn't taken: the request keeps waiting, with the reason on the screen, and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker, so an intent never waits in an approved state. The rate limit is judged when an intent is sent and not again.

P-85, docs/DESIGN.md and docs/proposals/control-plane.md.