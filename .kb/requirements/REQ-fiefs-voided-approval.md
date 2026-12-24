---
title: A fief whose approval was voided keeps only its lease and its account, says why, and needs a new approval
status: open
semantic_text: An approved fief whose approval is voided returns to proposed with the lease it asked for and without the mode, gains setting, ceiling and drawdown limit that approval set; it records whether a kill or the removal of the passkey voided it until it leaves proposed; it is activated only after a new approval with its own terms; and a fief in any other state, and an unknown reason, are refused.
tags:
  - control-plane
  - decision:D-239
  - decision:D-275
  - decision:D-276
firmness: exploratory
origin:
  kind: agent
  ref: D-239, D-275 and D-276 in docs/DESIGN.md as 8b73b36e adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-24T09:13:30.187Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e74086d820b74a6fc4962d1ad3dafb172600c97058694de15051b8c4d1dafa5f
semantic_inventory:
  - claim_key: CLAIM-F31C264140BA6F73
    claim_text: An approved fief whose approval is voided returns to proposed with the lease it asked for and without the mode, gains setting, ceiling and drawdown limit that approval set
    role: descriptive
    status: missing
    span:
      start: 0
      end: 171
    subjects:
      - fiefs.voided_approval
  - claim_key: CLAIM-B8E3AAC167963534
    claim_text: it records whether a kill or the removal of the passkey voided it until it leaves proposed
    role: descriptive
    status: missing
    span:
      start: 173
      end: 263
    subjects:
      - fiefs.voided_approval
  - claim_key: CLAIM-3748A328C51BED72
    claim_text: it is activated only after a new approval with its own terms
    role: descriptive
    status: missing
    span:
      start: 265
      end: 325
    subjects:
      - fiefs.voided_approval
  - claim_key: CLAIM-3B5C6D3867AF62DC
    claim_text: and a fief in any other state, and an unknown reason, are refused
    role: descriptive
    status: missing
    span:
      start: 327
      end: 392
    subjects:
      - fiefs.voided_approval
logic_claims:
  - CLAIM-F31C264140BA6F73
  - CLAIM-B8E3AAC167963534
  - CLAIM-3748A328C51BED72
  - CLAIM-3B5C6D3867AF62DC
id: REQ-fiefs-voided-approval
type: req
---
An approved fief whose approval is voided returns to proposed with the lease it asked for and without the mode, gains setting, ceiling and drawdown limit that approval set; it records whether a kill or the removal of the passkey voided it until it leaves proposed; it is activated only after a new approval with its own terms; and a fief in any other state, and an unknown reason, are refused.

## Context

Reason not stated beyond the texts quoted below.

## Source

> A fief's lifecycle:
>
> A kill stands until the owner clears it, at each of its three scopes; an agent is one instance working one thesis, so a kill at agent scope covers that instance and its fief. While a kill stands, nothing in its scope is activated or re-approved, no intent is accepted or routed, and no agent in it is woken; the owner's own sale still works (D-271). A kill voids every approval in its scope not yet acted on: a waiting intent is released (D-249), and a fief approved but not yet active goes back to proposed. Clearing a kill is an approval (D-244) and re-activates nothing: each fief still needs its own re-approval (D-239). Where a kill covers a single fief, the screen may ask for both in one approval.
>
> How long an approval request lives depends on what it asks. A request to approve an order lives until the close of the trading session the order would trade in, or until the intent's own expiry if that comes first; for an intent sent after the close, that session is the next one. A request for a new fief, a lease change, a mode change or a looser setting lives seven days. Any change to what is asked makes a new request, since the signature covers its exact hash. A passkey signature is used once, when it is given: it is kept with the approval as evidence and never accepted again. Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.

D-239, D-275, D-276, docs/DESIGN.md and docs/proposals/control-plane.md.