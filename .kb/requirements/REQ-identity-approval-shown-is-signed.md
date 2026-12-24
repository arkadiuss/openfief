---
title: What the built-in UI shows of a request is what is signed
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must give the built-in UI the exact bytes of a request that are signed and applied, and must refuse to begin an approval unless the UI gives the digest of the ID, kind, subject, content format, content and expiry it shows and they are the request's.
rationale: An approval means something only if the owner saw what they signed. The check stops a stale or mixed-up page before the signature, and one that rendered the content as another format. The contract has a page that can't render a kind and format offer no way to approve it. The check can't stop a compromised UI that shows one thing and sends the right digest; docs/concepts/identity.md says what remains. The design is the agent's.
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:29:58.559Z'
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
  - claim_key: CLAIM-C4C18BE71F89DAC9
    claim_text: applied, and must refuse to begin an approval unless the UI gives the digest of the ID, kind, subject, content format, content and expiry it shows and they are the request's
    role: exception
    status: ontology_gap
    span:
      start: 84
      end: 257
    subjects:
      - approval.shown_content
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8496359fca32154ac831e9b8bbdc63ea7831fd54e10cfa96d62fa95d21421ac9
logic_claims:
  - CLAIM-62433F7DEA08DF14
  - CLAIM-C4C18BE71F89DAC9
id: REQ-identity-approval-shown-is-signed
type: req
---
The core must give the built-in UI the exact bytes of a request that are signed and applied, and must refuse to begin an approval unless the UI gives the digest of the ID, kind, subject, content format, content and expiry it shows and they are the request's.

## Context

An approval means something only if the owner saw what they signed. The check stops a stale or mixed-up page before the signature, and one that rendered the content as another format. The contract has a page that can't render a kind and format offer no way to approve it. The check can't stop a compromised UI that shows one thing and sends the right digest; docs/concepts/identity.md says what remains. The design is the agent's.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.