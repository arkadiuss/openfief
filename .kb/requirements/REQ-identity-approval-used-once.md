---
title: A change is made with an approval once, and only as signed
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-276
semantic_text: The core must make a change with an approval only when the content it is about to apply is the content that was signed, and must use the approval once, in the transaction of the change, so that of two consumers with one approval only one makes its change.
rationale: D-244 binds the approval to the exact change. A signature that could be used twice, or for what the consumer changed since, would approve something the owner never saw. The conditional write in the consumer's own transaction is the agent's design.
origin:
  kind: agent
  ref: design-decisions, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T21:39:36.725Z'
semantic_inventory:
  - claim_key: CLAIM-EFF25304754F060D
    claim_text: The core must make a change with an approval only when the content it is about to apply is the content that was signed, and must use the approval once, in the transaction of the change, so that of two consumers with one approval only one makes its change
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 254
    subjects:
      - approval.use
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2035ea9bc354a21a9e145a702e1a694e82ef8ab14bc37d2e2a68c950238db927
logic_claims:
  - CLAIM-EFF25304754F060D
id: REQ-identity-approval-used-once
type: req
pair_reviews:
  - with: REQ-decision-d276-5-signature-used-once-kept-as-evidence
    verdict: no_conflict
    separated_by: 'one change for one approval, in the consumer''s transaction, against: the author''s own words on the signature, accepted once as it is given and kept; an approval that waits for its change is no second use of the signature'
    claims:
      - claim_key: CLAIM-EFF25304754F060D
      - claim_key: CLAIM-C0998EB1368F511B
    origin:
      kind: agent
      ref: 'The author''s answer to the coordinator, 2026-12-24: "Yes, no conflict" to the four approval pairs'
      approved_by: author, 2026-12-24
---
The core must make a change with an approval only when the content it is about to apply is the content that was signed, and must use the approval once, in the transaction of the change, so that of two consumers with one approval only one makes its change.

## Context

D-244 binds the approval to the exact change. A signature that could be used twice, or for what the consumer changed since, would approve something the owner never saw. The conditional write in the consumer's own transaction is the agent's design.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.
>
> A passkey signature is used once, when it is given: it is kept with the approval as evidence and never accepted again.

D-244 and D-276, docs/DESIGN.md.