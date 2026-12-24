---
title: The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections or two, whichever is more.
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections or two, whichever is more.
rationale: The second security review of approvals (2026-12-24) found that calls that hang were counted for each kind alone, so with a few kinds they could take every connection, and nobody could sign in or remove a passkey. The quarter is the agent's choice.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:51:19.373Z'
semantic_inventory:
  - claim_key: CLAIM-FB8F8CB07648D1EA
    claim_text: The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections or two, whichever is more
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 168
    subjects:
      - identity.approval_calls
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c0ac01cfe31b992b234f9a67cbe20528965e712d645aba77880bb66d020af2ca
logic_claims:
  - CLAIM-FB8F8CB07648D1EA
id: REQ-identity-approval-calls-bounded
type: req
---
The core must run no more calls to takers and enders at once, over all kinds and counted until each returns, than a quarter of its connections or two, whichever is more.

## Context

The second security review of approvals (2026-12-24) found that calls that hang were counted for each kind alone, so with a few kinds they could take every connection, and nobody could sign in or remove a passkey. The quarter is the agent's choice.

## Source

> Callbacks run within one process-wide bound that counts tries in flight, well below the pool size.

Coordinator session's brief, 2026-12-24, after the second security review (finding 3).