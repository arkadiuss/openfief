---
title: A lost answer is not a failure
status: open
firmness: exploratory
tags:
  - ui
  - approvals
semantic_text: When the core's answer to the owner's decision on a request never comes, the built-in UI must say that the outcome isn't known and open the request's page again.
rationale: The core may have taken the approval, or still be at it. Calling that a failure would have the owner decide again on something that was done.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the approvals page, 2026-12-24
  recorded_at: '2026-12-24T12:59:21.771Z'
semantic_inventory:
  - claim_key: CLAIM-F7317C569C327C55
    claim_text: When the core's answer to the owner's decision on a request never comes, the built-in UI must say that the outcome isn't known and open the request's page again
    role: condition
    status: missing
    span:
      start: 0
      end: 160
    subjects:
      - ui.lost_answer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2784caf3dbf629d1ab658a18d56fa98121e4ad4eb46f37751633237123e3a3eb
logic_claims:
  - CLAIM-F7317C569C327C55
id: REQ-ui-lost-answer
type: req
---
When the core's answer to the owner's decision on a request never comes, the built-in UI must say that the outcome isn't known and open the request's page again.

## Context

The core may have taken the approval, or still be at it. Calling that a failure would have the owner decide again on something that was done.

## Source

> on anything but a clear refusal, say that the outcome isn't known and reload the request's page

Coordinator session's brief, 2026-12-24, after the security review of the approvals page (L2).