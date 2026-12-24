---
title: The core does not start with a kind it can't check again
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-277
semantic_text: The core must not start with a kind of approval whose rules are to be checked again as the owner approves and that has no taker to check them.
rationale: The second security review of approvals (2026-12-24) found that only a comment said that a kind that authorizes orders must have a taker. Without one its approvals wait to be used, and D-277's check never runs.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:41:08.064Z'
semantic_inventory:
  - claim_key: CLAIM-224E4DA6312359D2
    claim_text: The core must not start with a kind of approval whose rules are to be checked again as the owner approves and that has no taker to check them
    role: normative
    status: missing
    span:
      start: 0
      end: 141
    subjects:
      - approval.recheck_taker
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5e92b884f67e1678d484d41db3d5e2e4de54569884658762518158625f521a4e
logic_claims:
  - CLAIM-224E4DA6312359D2
id: REQ-identity-approval-recheck-taker
type: req
---
The core must not start with a kind of approval whose rules are to be checked again as the owner approves and that has no taker to check them.

## Context

The second security review of approvals (2026-12-24) found that only a comment said that a kind that authorizes orders must have a taker. Without one its approvals wait to be used, and D-277's check never runs.

## Source

> Commit 3: 4 to 10, each as small as it can be.

Coordinator session's brief, 2026-12-24, after the second security review (finding 9).