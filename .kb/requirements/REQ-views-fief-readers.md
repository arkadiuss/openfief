---
title: Whoever may view an account reads the fiefs in it, and their thesis only with the thesis grant
status: open
firmness: exploratory
tags:
  - fiefs
  - identity
  - decision:D-297
  - decision:D-300
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:59.343Z'
rationale: A person the owner lets see an account sees what an agent does with it, and learns nothing that is only for the owner.
semantic_text: A viewer and a demo session read the fiefs in the accounts they may view, from the owner's first approval on, through a view plugin that serves browsers; they read a fief's thesis only with the thesis grant, in the latest version that a fief they have it for followed; a fief they may not see answers as one that doesn't exist, in the list, its pages and each call; they are given nothing that waits for the owner, no reason why an approval no longer holds and no name that an agent chose for an order; without an answer from the authorizer they are given no fief; a grant that ended is gone from the next call on.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a688bb957555531a55339c71afd70a3c09f0b3dd533d3a8f5978de61eb0cb04d
semantic_inventory:
  - claim_key: CLAIM-14F88890D52B3748
    claim_text: A viewer and a demo session read the fiefs in the accounts they may view, from the owner's first approval on, through a view plugin that serves browsers
    role: descriptive
    status: missing
    span:
      start: 0
      end: 152
    subjects:
      - views.fief_reader_grants
  - claim_key: CLAIM-0FA6B9A856B87DF3
    claim_text: they read a fief's thesis only with the thesis grant, in the latest version that a fief they have it for followed
    role: descriptive
    status: missing
    span:
      start: 154
      end: 267
    subjects:
      - views.fief_reader_grants
  - claim_key: CLAIM-5C52DE8BAAB3452C
    claim_text: a fief they may not see answers as one that doesn't exist, in the list, its pages and each call
    role: descriptive
    status: missing
    span:
      start: 269
      end: 364
    subjects:
      - views.fief_reader_grants
  - claim_key: CLAIM-5C06BCF1C1ACE023
    claim_text: they are given nothing that waits for the owner, no reason why an approval no longer holds and no name that an agent chose for an order
    role: descriptive
    status: missing
    span:
      start: 366
      end: 501
    subjects:
      - views.fief_reader_grants
  - claim_key: CLAIM-253037D48C05D1C1
    claim_text: without an answer from the authorizer they are given no fief
    role: descriptive
    status: missing
    span:
      start: 503
      end: 563
    subjects:
      - views.fief_reader_grants
  - claim_key: CLAIM-2D7629A66ABE3DF7
    claim_text: a grant that ended is gone from the next call on
    role: descriptive
    status: missing
    span:
      start: 565
      end: 613
    subjects:
      - views.fief_reader_grants
logic_claims:
  - CLAIM-14F88890D52B3748
  - CLAIM-0FA6B9A856B87DF3
  - CLAIM-5C52DE8BAAB3452C
  - CLAIM-5C06BCF1C1ACE023
  - CLAIM-253037D48C05D1C1
  - CLAIM-2D7629A66ABE3DF7
id: REQ-views-fief-readers
type: req
---
A viewer and a demo session read the fiefs in the accounts they may view, from the owner's first approval on, through a view plugin that serves browsers; they read a fief's thesis only with the thesis grant, in the latest version that a fief they have it for followed; a fief they may not see answers as one that doesn't exist, in the list, its pages and each call; they are given nothing that waits for the owner, no reason why an approval no longer holds and no name that an agent chose for an order; without an answer from the authorizer they are given no fief; a grant that ended is gone from the next call on.

## Context

The core decides in every call and filters the answer, so a page can't show what it didn't get.

## Source

Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31.