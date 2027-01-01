---
title: The owner's sale is stored whole, once for each fief it names
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-266
  - decision:D-271
semantic_text: The owner's sale of a fief stores its sale intents, their reservations and the sale the owner signed in one transaction or stores nothing; what is signed is the percentage below the latest price and the units of each holding the owner was shown, and each limit is worked out from the latest price as the sale is made; a fief that no longer has just those units to sell is refused and nothing of it is sold, while the other fiefs of the same signature are sold; the same signature sells once for each fief, and again returns the sales it made; a holding whose price can't be told is returned for the owner to price and holds back no other; a sale is refused when its quotes are more than ten seconds old, when the fees can't be read or while the audit log takes no entry; a kill, the fief's mode and a missing reconciliation don't stop it; a sale whose trading session's close nobody can tell has no end, and the preview and the result say so; on an account that has no trading connection now it is refused as that and stores nothing, whatever else can't be read, unless the core serves the orders the owner places by hand.
rationale: 'The owner presses once and has to know what was sold: a second sale of the same units, or units they never saw, would be worse than a refusal.'
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-31T13:45:32.924Z'
semantic_inventory:
  - claim_key: CLAIM-29A9B528A166FE64
    claim_text: The owner's sale of a fief stores its sale intents, their reservations and the sale the owner signed in one transaction or stores nothing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 137
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-340BE1B2369E0BB2
    claim_text: what is signed is the percentage below the latest price and the units of each holding the owner was shown, and each limit is worked out from the latest price as the sale is made
    role: descriptive
    status: missing
    span:
      start: 139
      end: 316
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-EA76D03A20E4A036
    claim_text: a fief that no longer has just those units to sell is refused and nothing of it is sold, while the other fiefs of the same signature are sold
    role: descriptive
    status: missing
    span:
      start: 318
      end: 459
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-4F8E5692FABD2938
    claim_text: the same signature sells once for each fief, and again returns the sales it made
    role: descriptive
    status: missing
    span:
      start: 461
      end: 541
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-C997ED02C5EF1881
    claim_text: a holding whose price can't be told is returned for the owner to price and holds back no other
    role: normative
    status: missing
    span:
      start: 543
      end: 637
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-6509CF1F074F6B41
    claim_text: a sale is refused when its quotes are more than ten seconds old, when the fees can't be read or while the audit log takes no entry
    role: normative
    status: ontology_gap
    span:
      start: 639
      end: 769
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-380C95A35CCC82F8
    claim_text: a kill, the fief's mode and a missing reconciliation don't stop it
    role: descriptive
    status: missing
    span:
      start: 771
      end: 837
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-B74DF20F5D3AAC70
    claim_text: a sale whose trading session's close nobody can tell has no end, and the preview and the result say so
    role: descriptive
    status: missing
    span:
      start: 839
      end: 941
    subjects:
      - execution.owner_sale
  - claim_key: CLAIM-39A5A67AFC799806
    claim_text: on an account that has no trading connection now it is refused as that and stores nothing, whatever else can't be read, unless the core serves the orders the owner places by hand
    role: exception
    status: ontology_gap
    span:
      start: 943
      end: 1121
    subjects:
      - execution.owner_sale
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 671ef73b59ab1d268baf817f1ef6d4526614c713c51fe5e21d783c3614d99f62
logic_claims:
  - CLAIM-29A9B528A166FE64
  - CLAIM-340BE1B2369E0BB2
  - CLAIM-EA76D03A20E4A036
  - CLAIM-4F8E5692FABD2938
  - CLAIM-C997ED02C5EF1881
  - CLAIM-6509CF1F074F6B41
  - CLAIM-380C95A35CCC82F8
  - CLAIM-B74DF20F5D3AAC70
  - CLAIM-39A5A67AFC799806
id: REQ-execution-owner-sale
type: req
---
The owner's sale of a fief stores its sale intents, their reservations and the sale the owner signed in one transaction or stores nothing; what is signed is the percentage below the latest price and the units of each holding the owner was shown, and each limit is worked out from the latest price as the sale is made; a fief that no longer has just those units to sell is refused and nothing of it is sold, while the other fiefs of the same signature are sold; the same signature sells once for each fief, and again returns the sales it made; a holding whose price can't be told is returned for the owner to price and holds back no other; a sale is refused when its quotes are more than ten seconds old, when the fees can't be read or while the audit log takes no entry; a kill, the fief's mode and a missing reconciliation don't stop it; a sale whose trading session's close nobody can tell has no end, and the preview and the result say so; on an account that has no trading connection now it is refused as that and stores nothing, whatever else can't be read, unless the core serves the orders the owner places by hand.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30.