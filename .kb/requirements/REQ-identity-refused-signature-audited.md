---
title: A refused kill, sale or revocation signature is audited.
status: open
firmness: exploratory
tags:
  - identity
semantic_text: A refused kill, sale or revocation signature of the owner's session must be entered once in the audit log without anything of the credential, and the entry of a kill must never delay or fail its answer.
rationale: A refused approval is entered, and these three were not. D-275 keeps a kill working while the rest of the core doesn't.
origin:
  kind: agent
  ref: The review of alpha.4 on refused kill, sale and revocation signatures that left no audit entry
  recorded_at: '2027-01-01T18:01:55.000Z'
semantic_inventory:
  - claim_key: CLAIM-50646146F4570E60
    claim_text: A refused kill, sale or revocation signature of the owner's session must be entered once in the audit log without anything of the credential
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 140
    subjects:
      - FACT-SUBJECT-IDENTITY-REFUSED-SIGNATURE
  - claim_key: CLAIM-87BBC5AF71424652
    claim_text: the entry of a kill must never delay or fail its answer
    role: normative
    status: ontology_gap
    span:
      start: 146
      end: 201
    subjects:
      - FACT-SUBJECT-IDENTITY-REFUSED-SIGNATURE
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8596ab35109a3bb645a5b2f0641f03ae1a86e46a283466cbceb3fa05070916bd
logic_claims:
  - CLAIM-50646146F4570E60
  - CLAIM-87BBC5AF71424652
id: REQ-identity-refused-signature-audited
type: req
---
A refused kill, sale or revocation signature of the owner's session must be entered once in the audit log without anything of the credential, and the entry of a kill must never delay or fail its answer.

## Context

A refused approval is entered, and these three were not. D-275 keeps a kill working while the rest of the core doesn't.

## Source

The review of alpha.4 on refused kill, sale and revocation signatures that left no audit entry.