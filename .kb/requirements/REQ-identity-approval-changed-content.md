---
title: A changed content needs a new request, which supersedes the pending one
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-276
semantic_text: A request's content must never change; a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change, except that one for exactly what is open must return that request.
rationale: 'D-276 makes any change to what is asked a new request. That the new one ends the pending one, also when it was approved and not used, is the agent''s reading. The second security review of approvals (2026-12-24) found that a context that asks for the same again and again stored a request each time, so the open one is returned. One the owner approved is not: their yes is for the request they saw.'
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:40:54.276Z'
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
  - claim_key: CLAIM-BC0BC356389E8885
    claim_text: a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change, except that one for exactly what is open must return that request
    role: exception
    status: ontology_gap
    span:
      start: 39
      end: 261
    subjects:
      - approval.pending_request
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b75e7880d18dd3bc565064bcd12b45a5b8fca7effd94d9333db2c5ff10e259e
logic_claims:
  - CLAIM-9DDA1D8E56E31861
  - CLAIM-BC0BC356389E8885
id: REQ-identity-approval-changed-content
type: req
pair_reviews:
  - with: REQ-decision-d276-4-any-change-makes-a-new-request
    verdict: no_conflict
    separated_by: 'that a request never changes and what a new one does to the pending one, against: the author''s own words that any change makes a new request; ending the pending one is added and takes nothing from it. The exception is for a request in which nothing changed, of which the author''s words say nothing'
    claims:
      - claim_key: CLAIM-9DDA1D8E56E31861
      - claim_key: CLAIM-BC0BC356389E8885
      - claim_key: CLAIM-DB87106BABE9E718
    origin:
      kind: agent
      ref: 'The author''s answer to the coordinator, 2026-12-24: "Yes, no conflict" to the four approval pairs'
      approved_by: author, 2026-12-24
---
A request's content must never change; a new request for the same kind and subject must supersede the one that is open, or approved and not used, so that at most one of them can lead to a change, except that one for exactly what is open must return that request.

## Context

D-276 makes any change to what is asked a new request. That the new one ends the pending one, also when it was approved and not used, is the agent's reading. The second security review of approvals (2026-12-24) found that a context that asks for the same again and again stored a request each time, so the open one is returned. One the owner approved is not: their yes is for the request they saw.

## Source

> Any change to what is asked makes a new request, since the signature covers its exact hash.

D-276, docs/DESIGN.md, and the coordinator session's brief, 2026-12-24 (finding 4).