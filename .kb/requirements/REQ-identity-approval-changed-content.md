---
title: A changed content needs a new request, which supersedes the pending one
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-276
semantic_text: A request's content must never change; a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change.
rationale: D-276 makes any change to what is asked a new request. That the new one ends the pending one, also when it was approved and not used, is the agent's reading.
origin:
  kind: agent
  ref: design-decisions, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T21:39:28.512Z'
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
pair_reviews:
  - with: REQ-decision-d276-4-any-change-makes-a-new-request
    verdict: no_conflict
    separated_by: 'that a request never changes and what a new one does to the pending one, against: the author''s own words that any change makes a new request; ending the pending one is added and takes nothing from it'
    claims:
      - claim_key: CLAIM-9DDA1D8E56E31861
      - claim_key: CLAIM-3644B9AA0B25AF1D
      - claim_key: CLAIM-DB87106BABE9E718
    origin:
      kind: agent
      ref: Agent's review of the pair as it was recorded, not shown to the author, 2026-12-23
---
A request's content must never change; a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change.

## Context

D-276 makes any change to what is asked a new request. That the new one ends the pending one, also when it was approved and not used, is the agent's reading.

## Source

> Any change to what is asked makes a new request, since the signature covers its exact hash.

D-276, docs/DESIGN.md.