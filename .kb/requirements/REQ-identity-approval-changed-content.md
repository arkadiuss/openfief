---
title: A changed content needs a new request, which supersedes the pending one
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - P-84
semantic_text: A request's content must never change; a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change.
rationale: D-244 binds the approval to the exact change, so what changed was not approved. P-84, a proposal, says changed content is a new request; superseding an approval not used yet too is the agent's reading.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:55.435Z'
semantic_inventory:
  - claim_key: CLAIM-9DDA1D8E56E31861
    claim_text: A request's content must never change
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 37
    subjects:
      - approval.pending_request
  - claim_key: CLAIM-3644B9AA0B25AF1D
    claim_text: a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change
    role: normative
    status: missing
    span:
      start: 39
      end: 194
    subjects:
      - approval.pending_request
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d062018e4f462928e50f8d320184a7880850a82fe989eb142e5f949838e1699c
logic_claims:
  - CLAIM-9DDA1D8E56E31861
  - CLAIM-3644B9AA0B25AF1D
id: REQ-identity-approval-changed-content
type: req
---
A request's content must never change; a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change.

## Context

D-244 binds the approval to the exact change, so what changed was not approved. P-84, a proposal, says changed content is a new request; superseding an approval not used yet too is the agent's reading.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md. P-84, docs/proposals, not decided.