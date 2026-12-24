---
title: No failure of the context that asked keeps an approval in force
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-276
semantic_text: When the owner denies or withdraws an approval, signs out everywhere taking approvals back, or removes the passkey that signed it, or when it expires, the core must store its end whatever the context that asked does, and must keep asking that context to let go, with growing pauses and a time limit, until it does.
rationale: A bug in the code that asked must not keep a stolen passkey enrolled or its approvals usable. What that context holds stays held meanwhile, which is the safe side. The coordinator session asked for it; the note, the claim, the pauses and the limits are the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-23T22:34:36.028Z'
semantic_inventory:
  - claim_key: CLAIM-5C6753C8541835F5
    claim_text: When the owner denies or withdraws an approval, signs out everywhere taking approvals back, or removes the passkey that signed it, or when it expires, the core must store its end whatever the context that asked does, and must keep asking that context to let go, with growing pauses and a time limit, until it does
    role: condition
    status: missing
    span:
      start: 0
      end: 313
    subjects:
      - approval.end_failure
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ebe0ea2529ed6ed7267ab79b6518344e9549c141f4860def2b0c0e9368a46c6e
logic_claims:
  - CLAIM-5C6753C8541835F5
id: REQ-identity-approval-end-stands
type: req
---
When the owner denies or withdraws an approval, signs out everywhere taking approvals back, or removes the passkey that signed it, or when it expires, the core must store its end whatever the context that asked does, and must keep asking that context to let go, with growing pauses and a time limit, until it does.

## Context

A bug in the code that asked must not keep a stolen passkey enrolled or its approvals usable. What that context holds stays held meanwhile, which is the safe side. The coordinator session asked for it; the note, the claim, the pauses and the limits are the agent's design.

## Source

> Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.

D-276, docs/DESIGN.md.