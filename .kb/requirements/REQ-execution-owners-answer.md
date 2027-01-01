---
title: The event says when it is the owner's answer to the agent
status: open
firmness: exploratory
tags:
  - control-plane
semantic_text: An event of an intent or its order says that it is the owner's answer to an intent of the agent's when its approval is the one the intent was routed on, or when it comes of the owner's session and the intent has no order.
rationale: 'The core told this apart from the approval and the session after the fact; the ledger knows it as it publishes. Exploratory: it keeps what the core did, including for a lower mode and for an order settled on the owner''s word, for the author to confirm or change.'
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": typed kinds for the events'
  recorded_at: '2027-01-01T22:58:45.000Z'
semantic_inventory:
  - claim_key: CLAIM-29FB4C9419CC14EA
    claim_text: An event of an intent or its order says that it is the owner's answer to an intent of the agent's when its approval is the one the intent was routed on, or when it comes of the owner's session and the intent has no order
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 220
    subjects:
      - execution.owners_answer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4c045a5fe5767ba9db6c9091226540936f40192f657d13d6e126c84812773b5e
logic_claims:
  - CLAIM-29FB4C9419CC14EA
id: REQ-execution-owners-answer
type: req
---
An event of an intent or its order says that it is the owner's answer to an intent of the agent's when its approval is the one the intent was routed on, or when it comes of the owner's session and the intent has no order.

## Context

The core told this apart from the approval and the session after the fact; the ledger knows it as it publishes. Exploratory: it keeps what the core did, including for a lower mode and for an order settled on the owner's word, for the author to confirm or change.

## Source

docs/dev/code-organization.md, "The composition root": typed kinds for the events.