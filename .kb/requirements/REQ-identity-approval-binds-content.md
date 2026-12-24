---
title: An approval's signature is over the hash of the exact request
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The owner's passkey signature on an approval must be over the hash of the request's ID, kind, subject, exact content and times and a nonce of the ceremony, so that it approves no other request, nor the same content asked for again.
rationale: D-244 binds the signature to the hash of the exact intent or change. Binding the request's ID, its expiry and a nonce as well keeps an assertion from being replayed for a second request with the same content; that part is the agent's reading. Content is the consumer's own versioned bytes, so identity knows none of the kinds.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:23:48.229Z'
semantic_inventory:
  - claim_key: CLAIM-75D2E298A6E80F1B
    claim_text: The owner's passkey signature on an approval must be over the hash of the request's ID, kind, subject, exact content and times and a nonce of the ceremony, so that it approves no other request, nor the same content asked for again
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 230
    subjects:
      - approval.signed_content
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8abe0a4db9a1336ac6601d1af7c52dcd8e73850bd61b023eda55541fbcd092ee
logic_claims:
  - CLAIM-75D2E298A6E80F1B
id: REQ-identity-approval-binds-content
type: req
pair_reviews:
  - with: REQ-decision-d244-1-signature-bound-to-the-exact-change
    verdict: no_conflict
    separated_by: 'how the core meets the decision, by what it hashes beside the content, against: the author''s own words on where, in which session and over what an approval is signed; everything the first adds makes the signature good for less, never for more'
    claims:
      - claim_key: CLAIM-75D2E298A6E80F1B
      - claim_key: CLAIM-1FD0100E16DFCD43
    origin:
      kind: agent
      ref: 'The author''s answer to the coordinator, 2026-12-24: "Yes, no conflict" to the four approval pairs'
      approved_by: author, 2026-12-24
---
The owner's passkey signature on an approval must be over the hash of the request's ID, kind, subject, exact content and times and a nonce of the ceremony, so that it approves no other request, nor the same content asked for again.

## Context

D-244 binds the signature to the hash of the exact intent or change. Binding the request's ID, its expiry and a nonce as well keeps an assertion from being replayed for a second request with the same content; that part is the agent's reading. Content is the consumer's own versioned bytes, so identity knows none of the kinds.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.