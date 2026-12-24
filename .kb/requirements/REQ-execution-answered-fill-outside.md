---
title: A kept fill that is no fief's is booked on its account as it stands, or not at all
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-294
  - decision:D-281
semantic_text: A kept fill is booked on the account it names, outside any fief, once the owner has said of every fief it may be of that it isn't that fief's; one whose report lacks the account, the instrument, the side or the time, or whose execution ID is booked, is booked nowhere.
rationale: 'A fill that another fief may hold isn''t the account''s yet. Nothing is made up for one that lacks something: the comparison with the broker shows the difference instead (D-281), and the intent''s instrument and side say nothing of another order''s fill.'
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:12.369Z'
semantic_inventory:
  - claim_key: CLAIM-71826355F562E8FA
    claim_text: A kept fill is booked on the account it names, outside any fief, once the owner has said of every fief it may be of that it isn't that fief's
    role: descriptive
    status: missing
    span:
      start: 0
      end: 141
    subjects:
      - execution.answered-fill
  - claim_key: CLAIM-907351535B9F7084
    claim_text: one whose report lacks the account, the instrument, the side or the time, or whose execution ID is booked, is booked nowhere
    role: descriptive
    status: missing
    span:
      start: 143
      end: 267
    subjects:
      - execution.answered-fill
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d024ff08dedf052d979ccd817ba90efb2b9df477f2784b97c1b9f19c561fcb6d
logic_claims:
  - CLAIM-71826355F562E8FA
  - CLAIM-907351535B9F7084
id: REQ-execution-answered-fill-outside
type: req
---
A kept fill is booked on the account it names, outside any fief, once the owner has said of every fief it may be of that it isn't that fief's; one whose report lacks the account, the instrument, the side or the time, or whose execution ID is booked, is booked nowhere.

## Context

A fill that another fief may hold isn't the account's yet. Nothing is made up for one that lacks something: the comparison with the broker shows the difference instead (D-281), and the intent's instrument and side say nothing of another order's fill.

## Source

> **[D-294]** "It isn't this fief's" ends the keeping: the fill stays as a record with the owner's answer. Where it can be booked as it stands, it is booked on the account it names, outside any fief, as D-247 does for a closed fief.
>
> **[D-294]** Where it can't, because it has no time or its execution ID is already booked, nothing is booked and no ID is made up for it: [...] until then reconciliation shows any difference (D-281).

Author decisions D-279, D-280, D-292 and D-294, its first answer, in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.