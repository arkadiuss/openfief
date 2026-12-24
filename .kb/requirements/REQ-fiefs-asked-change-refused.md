---
title: A rule ends the request, a doubt leaves it
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: When a rule denies a signed change of a fief as its approval is taken, the request must end with the rule's name, and when a rule can't be checked, the request must wait on.
rationale: A denial by a rule holds for that exact change, so the owner has to ask anew. A busy fief or a connection nobody knows says nothing about the change, so the owner can approve it later.
origin:
  kind: agent
  ref: Coordinator session's brief for the first kinds of approval, 2026-12-24
  recorded_at: '2026-12-24T14:36:03.293Z'
semantic_inventory:
  - claim_key: CLAIM-200C41F463511209
    claim_text: When a rule denies a signed change of a fief as its approval is taken, the request must end with the rule's name
    role: condition
    status: missing
    span:
      start: 0
      end: 112
    subjects:
      - fiefs.asked_refusal
  - claim_key: CLAIM-FEF4F6C9424BE1BD
    claim_text: when a rule can't be checked, the request must wait on
    role: condition
    status: missing
    span:
      start: 118
      end: 172
    subjects:
      - fiefs.asked_refusal
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 769d451609f91b61ec9375c7c82b9697a8dfd4f10ba597b5ccf7b69b33c6bcee
logic_claims:
  - CLAIM-200C41F463511209
  - CLAIM-FEF4F6C9424BE1BD
id: REQ-fiefs-asked-change-refused
type: req
---
When a rule denies a signed change of a fief as its approval is taken, the request must end with the rule's name, and when a rule can't be checked, the request must wait on.

## Context

A denial by a rule holds for that exact change, so the owner has to ask anew. A busy fief or a connection nobody knows says nothing about the change, so the owner can approve it later.

## Source

> Rules are checked again when it is taken (cash of the account, sleeve, usage).

Coordinator session's brief for the first kinds of approval, 2026-12-24.