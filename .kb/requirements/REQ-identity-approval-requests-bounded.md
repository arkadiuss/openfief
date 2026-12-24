---
title: Pending approval requests are bounded and listed in pages
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must refuse a new approval request of a kind that has as many pending as its rules let it, and must list approvals in pages without their content.
rationale: A context that asks without end, by a fault or because an agent drives it, would bury what matters and fill the list with up to 64 KiB for each request. The bound counts what other transactions committed, so requests made at one moment can go a little over it.
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:30:09.922Z'
semantic_inventory:
  - claim_key: CLAIM-3A0DFB89AAB30945
    claim_text: The core must refuse a new approval request of a kind that has as many pending as its rules let it, and must list approvals in pages without their content
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 154
    subjects:
      - approval.volume
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 51f31366a120db89064f418d5cde066d5c38e0192af9a609835714528e05361f
logic_claims:
  - CLAIM-3A0DFB89AAB30945
id: REQ-identity-approval-requests-bounded
type: req
---
The core must refuse a new approval request of a kind that has as many pending as its rules let it, and must list approvals in pages without their content.

## Context

A context that asks without end, by a fault or because an agent drives it, would bury what matters and fill the list with up to 64 KiB for each request. The bound counts what other transactions committed, so requests made at one moment can go a little over it.

## Source

> Approvals happen in the built-in UI, in an owner session

D-244, docs/DESIGN.md.