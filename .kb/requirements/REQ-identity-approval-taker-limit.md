---
title: The context that takes an approval has a time limit
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-276
semantic_text: The core must give the context that asked a limited time to act on an approval as the owner gives it, and once that is over must take the approval as not given, keep nothing that context wrote and let the passkey that signed it be removed.
rationale: Code that hangs there keeps the owner waiting, and holds the records it locked and a database connection. It doesn't hold the passkey or the session, which are checked only as the transaction commits. The coordinator session asked for the limit, and later that it stays clearly below the half minute after which the built-in UI stops waiting; the ten seconds, which a kind can only shorten, and how it is cut off are the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T13:01:24.445Z'
semantic_inventory:
  - claim_key: CLAIM-1B1EBEFB9CFEDF09
    claim_text: The core must give the context that asked a limited time to act on an approval as the owner gives it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 100
    subjects:
      - approval.taker_limit
  - claim_key: CLAIM-E33840882C2DF02B
    claim_text: once that is over must take the approval as not given, keep nothing that context wrote and let the passkey that signed it be removed
    role: normative
    status: ontology_gap
    span:
      start: 106
      end: 238
    subjects:
      - approval.taker_limit
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0edff03fbc6097d8b9eb09070e054ad0b1bb1f915056e75562dc98212a4d109e
logic_claims:
  - CLAIM-1B1EBEFB9CFEDF09
  - CLAIM-E33840882C2DF02B
id: REQ-identity-approval-taker-limit
type: req
---
The core must give the context that asked a limited time to act on an approval as the owner gives it, and once that is over must take the approval as not given, keep nothing that context wrote and let the passkey that signed it be removed.

## Context

Code that hangs there keeps the owner waiting, and holds the records it locked and a database connection. It doesn't hold the passkey or the session, which are checked only as the transaction commits. The coordinator session asked for the limit, and later that it stays clearly below the half minute after which the built-in UI stops waiting; the ten seconds, which a kind can only shorten, and how it is cut off are the agent's design.

## Source

> Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.

D-276, docs/DESIGN.md.