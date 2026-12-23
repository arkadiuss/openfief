---
title: What the built-in UI shows of a request is the content that is signed
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must give the built-in UI the exact bytes of a request that are signed and applied, and must refuse to begin an approval unless the UI names the hash of the content it shows and it is the request's.
rationale: An approval means something only if the owner saw what they signed. The check stops a stale or mixed-up page before the signature. It can't stop a compromised UI that shows one thing and sends the right hash; docs/concepts/identity.md says what remains. The design is the agent's.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:36:02.831Z'
semantic_inventory:
  - claim_key: CLAIM-62433F7DEA08DF14
    claim_text: The core must give the built-in UI the exact bytes of a request that are signed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 79
    subjects:
      - approval.shown_content
  - claim_key: CLAIM-7A91101562BD7E4D
    claim_text: applied, and must refuse to begin an approval unless the UI names the hash of the content it shows and it is the request's
    role: exception
    status: ontology_gap
    span:
      start: 84
      end: 206
    subjects:
      - approval.shown_content
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9acc2782fa9d63abe857000c03407020101bb2d6933b3696d741b939aad4ec36
logic_claims:
  - CLAIM-62433F7DEA08DF14
  - CLAIM-7A91101562BD7E4D
id: REQ-identity-approval-shown-is-signed
type: req
---
The core must give the built-in UI the exact bytes of a request that are signed and applied, and must refuse to begin an approval unless the UI names the hash of the content it shows and it is the request's.

## Context

An approval means something only if the owner saw what they signed. The check stops a stale or mixed-up page before the signature. It can't stop a compromised UI that shows one thing and sends the right hash; docs/concepts/identity.md says what remains. The design is the agent's.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.