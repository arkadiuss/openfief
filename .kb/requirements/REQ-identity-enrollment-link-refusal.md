---
title: A refused enrollment link says so without the reason
status: open
firmness: default
tags:
  - identity
origin:
  kind: agent
  ref: Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session
  recorded_at: '2026-12-29T23:32:36.281Z'
rationale: Someone with a spent link has no session, so being told to sign in as the owner leads nowhere.
semantic_text: An enrollment link that can't be used must be refused with one text of its own, the same whether it was used, cancelled, expired, unknown or made for another address.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eea1e566c84c76d3143dde087c62ca2bbfe0d2fabb591722593fb41c712713fa
semantic_inventory:
  - claim_key: CLAIM-71FB6D4406FBC116
    claim_text: An enrollment link that can't be used must be refused with one text of its own, the same whether it was used, cancelled, expired, unknown or made for another address
    role: normative
    status: missing
    span:
      start: 0
      end: 165
    subjects:
      - identity.enrollment_link_refusal
logic_claims:
  - CLAIM-71FB6D4406FBC116
id: REQ-identity-enrollment-link-refusal
type: req
---
An enrollment link that can't be used must be refused with one text of its own, the same whether it was used, cancelled, expired, unknown or made for another address.

## Context

The Connect code stays PERMISSION_DENIED.

## Source

Review findings of 2026-12-29 on the deletion and error text changes, handed over by the coordinator session.