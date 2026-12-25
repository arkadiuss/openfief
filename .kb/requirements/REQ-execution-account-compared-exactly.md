---
title: The units and the cash of an account are compared exactly
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-280
  - decision:D-281
semantic_text: The gateway finds every difference between the units and the cash the broker reports for an account and those its ledger has, more as well as fewer, unless an order of a fief explains it; a difference that leaves the account too little for its fiefs suspends each fief that has some of it, and any other suspends none.
rationale: D-280 keeps the account for agents, so the ledger has all that is in it and a surplus is a difference too. D-281 has the orders decide first, and has a shortage suspend every fief that may lack something, since it can't be traced to one.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:59.940Z'
semantic_inventory:
  - claim_key: CLAIM-E4E5302A28CFDCB4
    claim_text: The gateway finds every difference between the units and the cash the broker reports for an account and those its ledger has, more as well as fewer, unless an order of a fief explains it
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 186
    subjects:
      - execution.account-amounts
  - claim_key: CLAIM-274AF01DC076CB99
    claim_text: a difference that leaves the account too little for its fiefs suspends each fief that has some of it, and any other suspends none
    role: descriptive
    status: missing
    span:
      start: 188
      end: 317
    subjects:
      - execution.account-amounts
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a08d03fe2c695fde94c6af21f5a6889ea7f24373a325d7789f0d4f03d60bc7a3
logic_claims:
  - CLAIM-E4E5302A28CFDCB4
  - CLAIM-274AF01DC076CB99
id: REQ-execution-account-compared-exactly
type: req
---
The gateway finds every difference between the units and the cash the broker reports for an account and those its ledger has, more as well as fewer, unless an order of a fief explains it; a difference that leaves the account too little for its fiefs suspends each fief that has some of it, and any other suspends none.

## Context

D-280 keeps the account for agents, so the ledger has all that is in it and a surplus is a difference too. D-281 has the orders decide first, and has a shortage suspend every fief that may lack something, since it can't be traced to one.

## Source

> **[D-280]** The gateway compares such an account with the ledger exactly, not only for a shortage, so a buy placed directly at the broker shows as well as a sale (D-281).
>
> **[D-281]** The comparison of orders decides first: a difference in one of the gateway's own orders [...] belongs to that order's fief and suspends it, also when the account shows a surplus. [...] A direct trade is booked on the account outside any fief, as a fill for a closed fief is (D-247), and raises an attention item (D-130) at once. It suspends every fief it leaves short.

Author decisions D-280 and D-281 in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.