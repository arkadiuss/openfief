---
title: The UI shows approvals only when the core asks for them
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - decision:D-244
semantic_text: The built-in UI must show nothing of approvals while the core serves no kind of approval, and must keep the link to them, without a count, when the core fails to answer.
rationale: A core older than approvals and one without a kind answer the same, so an older or newer UI works with either. A failure must not hide that something may wait. Following the answer 'unimplemented' is the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:08.376Z'
semantic_inventory:
  - claim_key: CLAIM-31F9A380A09067C7
    claim_text: The built-in UI must show nothing of approvals while the core serves no kind of approval, and must keep the link to them, without a count, when the core fails to answer
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 168
    subjects:
      - ui.approvals_visibility
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 08021b27497194a62d49b7c8c61fb076b754e719c834b7137f2a041ad9a92ded
logic_claims:
  - CLAIM-31F9A380A09067C7
id: REQ-ui-approvals-follow-the-core
type: req
---
The built-in UI must show nothing of approvals while the core serves no kind of approval, and must keep the link to them, without a count, when the core fails to answer.

## Context

A core older than approvals and one without a kind answer the same, so an older or newer UI works with either. A failure must not hide that something may wait. Following the answer 'unimplemented' is the agent's design.

## Source

> With no kind registered the page and its navigation entry don't show, and an older UI against a newer core, and the reverse, keep working.

Coordinator session's brief for the approvals page, 2026-12-24.