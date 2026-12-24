---
title: No approval service without a kind
status: open
firmness: exploratory
tags:
  - core
  - approvals
semantic_text: The core must not serve the approval service while no kind of approval is configured.
rationale: Nothing can wait then, and the UI takes the missing service as the sign to show nothing of approvals, the same answer an older core gives. The agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:43.194Z'
semantic_inventory:
  - claim_key: CLAIM-CDA976B273B5C5BF
    claim_text: The core must not serve the approval service while no kind of approval is configured
    role: normative
    status: missing
    span:
      start: 0
      end: 84
    subjects:
      - core.approval_service_mount
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 453432e0c3b597075b0f81960ce3467da33b09eaac126c50ef06a8ffa31ae7bf
logic_claims:
  - CLAIM-CDA976B273B5C5BF
id: REQ-core-no-approval-service-without-kind
type: req
---
The core must not serve the approval service while no kind of approval is configured.

## Context

Nothing can wait then, and the UI takes the missing service as the sign to show nothing of approvals, the same answer an older core gives. The agent's design.

## Source

> With no kind registered the page and its navigation entry don't show

Coordinator session's brief for the approvals page, 2026-12-24.